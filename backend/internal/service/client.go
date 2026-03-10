package service

import (
	"fmt"
	"os"
	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/email"
	"ovpn-admin/internal/model"
	"ovpn-admin/internal/openvpn"
	"ovpn-admin/internal/repository"
	"path/filepath"
	"time"

	"github.com/skip2/go-qrcode"
)

type ClientService struct {
	Repo       *repository.ClientRepository
	serverRepo *repository.ServerRepository
	pkiManager *openvpn.PKIManager
	configGen  *openvpn.ConfigGenerator
}

func NewClientService(repo *repository.ClientRepository, serverRepo *repository.ServerRepository, pkiManager *openvpn.PKIManager, configGen *openvpn.ConfigGenerator) *ClientService {
	return &ClientService{
		Repo:       repo,
		serverRepo: serverRepo,
		pkiManager: pkiManager,
		configGen:  configGen,
	}
}

// CreateClient 创建客户端
func (s *ClientService) CreateClient(req *CreateClientRequest) (*model.Client, string, error) {
	server, err := s.serverRepo.GetByID(req.ServerID)
	if err != nil {
		return nil, "", err
	}

	// 获取服务端实例的 PKI 目录
	instanceDir := filepath.Dir(filepath.Dir(server.ConfigPath))
	pkiDir := filepath.Join(instanceDir, "pki")
	
	// 证书有效期
	certExpireDays := req.CertExpireDays
	if certExpireDays == 0 {
		certExpireDays = 825 // 默认 825 天
	}
	
	// 为该实例创建 PKI 管理器
	instancePKI := openvpn.NewPKIManagerWithExpiry("/usr/share/easy-rsa", pkiDir, server.CAExpireDays, certExpireDays)

	// 检查证书是否已存在,不存在才生成
	certPath := instancePKI.GetCertPath(req.CommonName)
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		if err := instancePKI.GenClientCert(req.CommonName); err != nil {
			return nil, "", fmt.Errorf("gen client cert failed: %w", err)
		}
	}

	// 读取证书过期时间
	certExpiry, err := openvpn.GetCertExpiry(certPath)
	if err != nil {
		certExpiry = time.Now().AddDate(0, 0, certExpireDays)
	}

	// 生成 MFA 密钥
	var mfaSecret string
	if req.MFAEnabled {
		mfaSecret, err = auth.GenerateMFASecret()
		if err != nil {
			return nil, "", err
		}
	}

	// 生成随机密码
	plainPassword := email.GenerateRandomPassword()
	passwordHash := email.HashPassword(plainPassword)

	// 创建客户端记录
	client := &model.Client{
		ServerID:       &req.ServerID,
		CommonName:     req.CommonName,
		Username:       req.Username,
		Email:          req.Email,
		Password:       passwordHash,
		StaticIP:       req.StaticIP,
		Routes:         req.Routes,
		Enabled:        true,
		MFAEnabled:     req.MFAEnabled,
		MFASecret:      mfaSecret,
		CertExpireDays: certExpireDays,
		CertExpiry:     certExpiry,
	}

	if err := s.Repo.Create(client); err != nil {
		return nil, "", err
	}

	// 生成客户端特定配置(CCD) - 使用 username
	if req.StaticIP != "" || len(req.Routes) > 0 {
		ccdDir := filepath.Join(filepath.Dir(server.ConfigPath), "..", "ccd")
		if err := s.configGen.GenerateClientSpecificConfig(req.Username, req.StaticIP, []string{req.Routes}, ccdDir); err != nil {
			return nil, "", err
		}
	}

	return client, plainPassword, nil
}

// GenerateClientConfig 生成客户端配置文件
func (s *ClientService) GenerateClientConfig(clientID uint) (string, error) {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return "", err
	}

	if client.ServerID == nil {
		return "", fmt.Errorf("client has no server_id")
	}

	server, err := s.serverRepo.GetByID(*client.ServerID)
	if err != nil {
		return "", err
	}

	// 获取服务端实例的 PKI 目录
	instanceDir := filepath.Dir(filepath.Dir(server.ConfigPath))
	pkiDir := filepath.Join(instanceDir, "pki")
	instancePKI := openvpn.NewPKIManager("/usr/share/easy-rsa", pkiDir)

	// 读取证书和密钥
	ca, err := os.ReadFile(instancePKI.GetCAPath())
	if err != nil {
		return "", err
	}

	cert, err := os.ReadFile(instancePKI.GetCertPath(client.CommonName))
	if err != nil {
		return "", err
	}

	key, err := os.ReadFile(instancePKI.GetKeyPath(client.CommonName))
	if err != nil {
		return "", err
	}

	var tlsAuth string
	tlsAuthPath := filepath.Join(instanceDir, "config", "ta.key")
	if _, err := os.Stat(tlsAuthPath); err == nil {
		ta, _ := os.ReadFile(tlsAuthPath)
		tlsAuth = string(ta)
	}

	params := openvpn.ClientConfigParams{
		ServerHost:  server.PublicAddr,
		ServerPort:  server.Port,
		Protocol:    server.Protocol,
		CommonName:  client.CommonName,
		CA:          string(ca),
		Cert:        string(cert),
		Key:         string(key),
		TLSAuth:     tlsAuth,
		Cipher:      "AES-256-GCM",
		Auth:        "SHA256",
		Compression: "",
		MFAEnabled:  client.MFAEnabled,
	}

	return s.configGen.GenerateClientConfig(params)
}

// RevokeClient 吊销客户端证书
func (s *ClientService) RevokeClient(clientID uint) error {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return err
	}

	if client.ServerID == nil {
		return fmt.Errorf("client has no server_id")
	}

	server, err := s.serverRepo.GetByID(*client.ServerID)
	if err != nil {
		return err
	}

	// 获取实例 PKI
	instanceDir := filepath.Dir(filepath.Dir(server.ConfigPath))
	pkiDir := filepath.Join(instanceDir, "pki")
	instancePKI := openvpn.NewPKIManager("/usr/share/easy-rsa", pkiDir)

	if err := instancePKI.RevokeCert(client.CommonName); err != nil {
		return err
	}

	now := time.Now()
	client.Revoked = true
	client.RevokedAt = &now
	client.Enabled = false

	return s.Repo.Update(client)
}

// RenewClient 续期客户端证书
func (s *ClientService) RenewClient(clientID uint) error {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return err
	}

	if client.ServerID == nil {
		return fmt.Errorf("client has no server_id")
	}

	server, err := s.serverRepo.GetByID(*client.ServerID)
	if err != nil {
		return err
	}

	// 获取实例 PKI
	instanceDir := filepath.Dir(filepath.Dir(server.ConfigPath))
	pkiDir := filepath.Join(instanceDir, "pki")
	instancePKI := openvpn.NewPKIManager("/usr/share/easy-rsa", pkiDir)

	// 先吊销旧证书
	if err := instancePKI.RevokeCert(client.CommonName); err != nil {
		return err
	}

	// 生成新证书
	if err := instancePKI.GenClientCert(client.CommonName); err != nil {
		return err
	}

	client.CertExpiry = time.Now().AddDate(1, 0, 0)
	client.Revoked = false
	client.RevokedAt = nil

	return s.Repo.Update(client)
}

// GetMFAQRCode 获取客户端 MFA 二维码
func (s *ClientService) GetMFAQRCode(clientID uint) ([]byte, error) {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return nil, err
	}

	if !client.MFAEnabled || client.MFASecret == "" {
		return nil, fmt.Errorf("MFA not enabled for this client")
	}

	// 生成 TOTP URL
	url := auth.GenerateTOTPURL("OpenVPN", client.CommonName, client.MFASecret)
	
	// 生成二维码（使用 qrcode 库）
	qr, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		return nil, fmt.Errorf("generate QR code: %w", err)
	}
	
	return qr, nil
}

// ResetMFA 重置客户端 MFA
func (s *ClientService) ResetMFA(clientID uint) error {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return err
	}

	if !client.MFAEnabled {
		return fmt.Errorf("MFA not enabled for this client")
	}

	// 生成新的 MFA 密钥
	newSecret, err := auth.GenerateMFASecret()
	if err != nil {
		return err
	}

	client.MFASecret = newSecret
	return s.Repo.Update(client)
}

// ResetPassword 重置客户端密码
func (s *ClientService) ResetPassword(clientID uint) (string, error) {
	client, err := s.Repo.GetByID(clientID)
	if err != nil {
		return "", err
	}

	// 生成新密码
	newPassword := email.GenerateRandomPassword()
	client.Password = email.HashPassword(newPassword)

	if err := s.Repo.Update(client); err != nil {
		return "", err
	}

	return newPassword, nil
}

type CreateClientRequest struct {
	ServerID       uint   `json:"server_id"`
	CommonName     string `json:"common_name"`      // 证书名称(可共享)
	Username       string `json:"username"`         // 登录用户名(必须唯一)
	Email          string `json:"email"`
	StaticIP       string `json:"static_ip"`
	Routes         string `json:"routes"`
	MFAEnabled     bool   `json:"mfa_enabled"`
	CertExpireDays int    `json:"cert_expire_days"` // 证书有效期(天)，默认 825
}
