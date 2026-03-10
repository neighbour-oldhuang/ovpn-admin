package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/model"
	"ovpn-admin/internal/openvpn"
	"ovpn-admin/internal/repository"
	"time"
)

type K8sClientService struct {
	clientRepo *repository.ClientRepository
	k8sRepo    *repository.K8sServerRepository
	k8sService *K8sServerService // 用于获取 K8s 信息
}

func NewK8sClientService(clientRepo *repository.ClientRepository, k8sRepo *repository.K8sServerRepository, k8sService *K8sServerService) *K8sClientService {
	return &K8sClientService{
		clientRepo: clientRepo,
		k8sRepo:    k8sRepo,
		k8sService: k8sService,
	}
}

type CreateK8sClientRequest struct {
	K8sServerID    uint   `json:"k8s_server_id" binding:"required"`
	CommonName     string `json:"common_name" binding:"required"`
	Username       string `json:"username" binding:"required"`
	Email          string `json:"email"`
	StaticIP       string `json:"static_ip"`
	Routes         string `json:"routes"`
	MFAEnabled     bool   `json:"mfa_enabled"`
	CertExpireDays int    `json:"cert_expire_days"`
}

// CreateClient 为 K8s 服务创建客户端
func (s *K8sClientService) CreateClient(req *CreateK8sClientRequest) (*model.Client, error) {
	server, err := s.k8sRepo.GetByID(req.K8sServerID)
	if err != nil {
		return nil, err
	}

	certExpireDays := req.CertExpireDays
	if certExpireDays == 0 {
		certExpireDays = 825
	}

	// 使用内存 PKI 管理器生成证书
	pkiManager := openvpn.NewMemoryPKIManager(
		server.CACert, server.CAKey,
		server.CAExpireDays, certExpireDays,
	)

	// 生成客户端证书
	clientCert, clientKey, err := pkiManager.GenClientCertInMemory(req.CommonName)
	if err != nil {
		return nil, fmt.Errorf("gen client cert failed: %w", err)
	}

	certExpiry := time.Now().AddDate(0, 0, certExpireDays)

	// 生成 MFA 密钥
	var mfaSecret string
	if req.MFAEnabled {
		mfaSecret, err = auth.GenerateMFASecret()
		if err != nil {
			return nil, err
		}
	}

	// 生成 CCD 配置
	ccdConfig := ""
	if req.StaticIP != "" || req.Routes != "" {
		ccdConfig = s.generateCCDConfig(req.StaticIP, req.Routes)
	}

	// 创建客户端记录
	client := &model.Client{
		K8sServerID:    &req.K8sServerID,
		CommonName:     req.CommonName,
		Username:       req.Username,
		Email:          req.Email,
		StaticIP:       req.StaticIP,
		Routes:         req.Routes,
		Enabled:        true,
		MFAEnabled:     req.MFAEnabled,
		MFASecret:      mfaSecret,
		CertExpireDays: certExpireDays,
		CertExpiry:     certExpiry,
		ClientCert:     clientCert,
		ClientKey:      clientKey,
		CCDConfig:      ccdConfig,
	}

	if err := s.clientRepo.Create(client); err != nil {
		return nil, err
	}

	return client, nil
}

// GenerateClientConfig 生成客户端 .ovpn 配置
func (s *K8sClientService) GenerateClientConfig(clientID uint) (string, error) {
	client, err := s.clientRepo.GetByID(clientID)
	if err != nil {
		return "", err
	}

	if client.K8sServerID == nil {
		return "", fmt.Errorf("not a k8s client")
	}

	server, err := s.k8sRepo.GetByID(*client.K8sServerID)
	if err != nil {
		return "", err
	}

	// 解析 PublicAddr，分离地址和端口
	serverHost := server.PublicAddr
	serverPort := server.ServicePort
	
	if strings.Contains(serverHost, ":") {
		// PublicAddr 包含端口，需要分离
		parts := strings.Split(serverHost, ":")
		if len(parts) == 2 {
			serverHost = parts[0]
			if port, err := strconv.Atoi(parts[1]); err == nil {
				serverPort = port
			}
		}
	}

	params := openvpn.ClientConfigParams{
		ServerHost: serverHost,
		ServerPort: serverPort,
		Protocol:   server.Protocol,
		CommonName: client.CommonName,
		CA:         server.CACert,
		Cert:       client.ClientCert,
		Key:        client.ClientKey,
		TLSAuth:    server.TLSAuthKey,
		Cipher:     server.Cipher,
		Auth:       server.Auth,
		MFAEnabled: client.MFAEnabled,
	}

	configGen := openvpn.NewConfigGenerator("")
	config, err := configGen.GenerateClientConfig(params)
	if err != nil {
		return "", err
	}
	return config, nil
}

// ListClients 列出 K8s 服务的客户端
func (s *K8sClientService) ListClients(k8sServerID uint) ([]*model.Client, error) {
	return s.clientRepo.ListByK8sServer(k8sServerID)
}

// RevokeClient 吊销客户端证书
func (s *K8sClientService) RevokeClient(clientID uint) error {
	client, err := s.clientRepo.GetByID(clientID)
	if err != nil {
		return err
	}

	if client.K8sServerID == nil {
		return fmt.Errorf("not a k8s client")
	}

	server, err := s.k8sRepo.GetByID(*client.K8sServerID)
	if err != nil {
		return err
	}

	// 更新 CRL
	pkiManager := openvpn.NewMemoryPKIManager(
		server.CACert, server.CAKey,
		server.CAExpireDays, 825,
	)

	newCRL, err := pkiManager.RevokeCertInMemory(client.ClientCert, server.CRL)
	if err != nil {
		return err
	}

	// 更新数据库中的 CRL
	server.CRL = newCRL
	if err := s.k8sRepo.Update(server); err != nil {
		return err
	}

	// 更新 K8s ConfigMap 中的 CRL
	if err := s.k8sService.UpdateCRLInConfigMap(server); err != nil {
		return fmt.Errorf("update CRL in ConfigMap: %w", err)
	}

	// 标记客户端为已吊销
	now := time.Now()
	client.Revoked = true
	client.RevokedAt = &now
	return s.clientRepo.Update(client)
}

func (s *K8sClientService) generateCCDConfig(staticIP, routes string) string {
	config := ""
	if staticIP != "" {
		config += fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", staticIP)
	}
	if routes != "" {
		var routeList []string
		json.Unmarshal([]byte(routes), &routeList)
		for _, route := range routeList {
			config += fmt.Sprintf("iroute %s\n", route)
		}
	}
	return config
}
