package service

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"ovpn-admin/internal/model"
	"ovpn-admin/internal/openvpn"
	"ovpn-admin/internal/repository"
)

type ServerService struct {
	Repo         *repository.ServerRepository
	pkiManager   *openvpn.PKIManager
	configGen    *openvpn.ConfigGenerator
	ovpnImage    string // OpenVPN Docker 镜像名
	mgmtClients  map[uint]*openvpn.ManagementClient // 缓存 management 客户端
	mgmtMu       sync.RWMutex
}

func NewServerService(repo *repository.ServerRepository, pkiManager *openvpn.PKIManager, configGen *openvpn.ConfigGenerator) *ServerService {
	return &ServerService{
		Repo:        repo,
		pkiManager:  pkiManager,
		configGen:   configGen,
		ovpnImage:   "cir-p-main.erp.cn/devops/ovpn:latest",
		mgmtClients: make(map[uint]*openvpn.ManagementClient),
	}
}

// InitializeServer 异步初始化：先创建记录，后台执行初始化
func (s *ServerService) InitializeServer(req *InitServerRequest) (*model.ServerInstance, error) {
	instance := &model.ServerInstance{
		Name:       req.Name,
		PublicAddr: req.PublicAddr,
		MgmtHost:   "127.0.0.1", // 管理后台连接地址（host网络下用localhost）
		MgmtPort:   req.MgmtPort,
		Protocol:   req.Protocol,
		Port:       req.Port,
		Network:    req.Network,
		Netmask:    req.Netmask,
		Status:     "stopped",
		InitStatus: "pending",
		InitLog:    "等待初始化...",
	}
	if err := s.Repo.Create(instance); err != nil {
		return nil, err
	}

	// 后台异步执行
	go s.doInit(instance, req)

	return instance, nil
}

// doInit 后台执行初始化，将进度写入 InitLog
func (s *ServerService) doInit(instance *model.ServerInstance, req *InitServerRequest) {
	log := func(msg string) {
		instance.InitLog += "\n" + msg
		instance.UpdatedAt = time.Now()
		s.Repo.Update(instance)
	}
	fail := func(err error) {
		instance.InitStatus = "error"
		instance.InitLog += "\n❌ " + err.Error()
		s.Repo.Update(instance)
	}

	instance.InitStatus = "running"
	s.Repo.Update(instance)

	instanceDir := filepath.Join(req.BaseDir, req.Name)
	pkiDir := filepath.Join(instanceDir, "pki")
	configDir := filepath.Join(instanceDir, "config")
	ccdDir := filepath.Join(instanceDir, "ccd")
	logDir := filepath.Join(instanceDir, "log")

	for _, dir := range []string{pkiDir, configDir, ccdDir, logDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fail(fmt.Errorf("创建目录失败: %w", err))
			return
		}
	}

	caExpireDays := req.CAExpireDays
	if caExpireDays == 0 {
		caExpireDays = 3650 // 默认 10 年
	}
	pki := openvpn.NewPKIManagerWithExpiry(req.EasyRSAPath, pkiDir, caExpireDays, 825)

	log("⏳ 初始化 PKI...")
	if err := pki.InitPKI(); err != nil {
		fail(fmt.Errorf("init PKI: %w", err))
		return
	}

	log("⏳ 生成 CA 证书...")
	if err := pki.BuildCA(req.Name + "-CA"); err != nil {
		fail(fmt.Errorf("build CA: %w", err))
		return
	}

	log("⏳ 生成服务端证书...")
	if err := pki.GenServerCert(req.Name + "-server"); err != nil {
		fail(fmt.Errorf("gen server cert: %w", err))
		return
	}

	dhSize := req.DHKeySize
	if dhSize == 0 {
		dhSize = 2048
	}
	log(fmt.Sprintf("⏳ 生成 DH 参数（%d 位，需要一些时间）...", dhSize))
	if err := pki.GenDHWithSize(dhSize); err != nil {
		fail(fmt.Errorf("gen DH: %w", err))
		return
	}

	log("⏳ 生成 CRL...")
	if err := pki.GenCRL(); err != nil {
		fail(fmt.Errorf("gen CRL: %w", err))
		return
	}

	log("⏳ 生成 TLS-Auth 密钥...")
	tlsAuthPath := filepath.Join(configDir, "ta.key")
	if err := pki.GenTLSAuth(tlsAuthPath); err != nil {
		fail(fmt.Errorf("gen tls-auth: %w", err))
		return
	}

	log("⏳ 生成服务端配置...")
	configPath := filepath.Join(configDir, "server.conf")
	
	// 容器内路径映射：宿主机 instanceDir -> 容器 /etc/openvpn
	configParams := openvpn.ServerConfigParams{
		Port:            req.Port,
		Protocol:        req.Protocol,
		Network:         req.Network,
		Netmask:         req.Netmask,
		DNS:             req.DNS,
		Routes:          req.Routes,
		Cipher:          req.Cipher,
		Auth:            req.Auth,
		MgmtHost:        "0.0.0.0",
		MgmtPort:        req.MgmtPort,
		CAPath:          "/etc/openvpn/pki/ca.crt",
		CertPath:        "/etc/openvpn/pki/issued/" + req.Name + "-server.crt",
		KeyPath:         "/etc/openvpn/pki/private/" + req.Name + "-server.key",
		DHPath:          "/etc/openvpn/pki/dh.pem",
		TLSAuthPath:     "/etc/openvpn/config/ta.key",
		CRLPath:         "/etc/openvpn/pki/crl.pem",
		ClientConfigDir: "/etc/openvpn/ccd",
		LogPath:         "/etc/openvpn/log/openvpn.log",
		StatusPath:      "/etc/openvpn/log/status.log",
		Compression:     req.Compression,
		MaxClients:      req.MaxClients,
		TLSVersionMin:   req.TLSVersionMin,
		RedirectGateway: req.RedirectGateway,
		ClientToClient:  req.ClientToClient,
		DuplicateCN:     req.DuplicateCN,
		IPv6Network:     req.IPv6Network,
	}
	if err := s.configGen.GenerateServerConfig(configParams, configPath); err != nil {
		fail(fmt.Errorf("generate config: %w", err))
		return
	}

	instance.ConfigPath = configPath
	instance.InitStatus = "done"
	instance.InitLog += "\n✅ 初始化完成！"
	
	// 读取 CA 过期时间
	instance.CAExpireDays = caExpireDays
	if caExpiry, err := openvpn.GetCertExpiry(pki.GetCAPath()); err == nil {
		instance.CAExpiry = caExpiry
	}
	
	// 保存配置参数
	dnsJSON, _ := json.Marshal(req.DNS)
	routesJSON, _ := json.Marshal(req.Routes)
	instance.DNS = string(dnsJSON)
	instance.Routes = string(routesJSON)
	instance.Cipher = req.Cipher
	instance.Auth = req.Auth
	instance.Compression = req.Compression
	instance.MaxClients = req.MaxClients
	instance.TLSVersionMin = req.TLSVersionMin
	instance.RedirectGateway = req.RedirectGateway
	instance.ClientToClient = req.ClientToClient
	instance.DuplicateCN = req.DuplicateCN
	instance.IPv6Network = req.IPv6Network
	
	s.Repo.Update(instance)
}

// setupHostNetwork 配置宿主机 iptables 和内核参数
func setupHostNetwork(network, netmask string) error {
	// 确保 ip_forward 开启（运行时，不持久化）
	exec.Command("sysctl", "-w", "net.ipv4.ip_forward=1").Run()

	// 获取默认出口网卡
	out, err := exec.Command("sh", "-c", "ip route | awk '/^default/{print $5; exit}'").Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return fmt.Errorf("无法获取默认网卡")
	}
	iface := strings.TrimSpace(string(out))

	// CIDR 格式
	cidr := networkToCIDR(network, netmask)

	// MASQUERADE：VPN 客户端访问外网
	exec.Command("iptables", "-t", "nat", "-C", "POSTROUTING",
		"-s", cidr, "-o", iface, "-j", "MASQUERADE").Run()
	exec.Command("iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", cidr, "-o", iface, "-j", "MASQUERADE").Run()

	// FORWARD：允许 tun → iface 转发
	exec.Command("iptables", "-C", "FORWARD",
		"-i", "tun+", "-o", iface, "-j", "ACCEPT").Run()
	exec.Command("iptables", "-A", "FORWARD",
		"-i", "tun+", "-o", iface, "-j", "ACCEPT").Run()

	// FORWARD：允许已建立连接的回包
	exec.Command("iptables", "-C", "FORWARD",
		"-i", iface, "-o", "tun+", "-m", "state",
		"--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()
	exec.Command("iptables", "-A", "FORWARD",
		"-i", iface, "-o", "tun+", "-m", "state",
		"--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()

	return nil
}

// cleanupHostNetwork 清理 iptables 规则
func cleanupHostNetwork(network, netmask string) {
	out, _ := exec.Command("sh", "-c", "ip route | awk '/^default/{print $5; exit}'").Output()
	iface := strings.TrimSpace(string(out))
	if iface == "" {
		return
	}
	cidr := networkToCIDR(network, netmask)

	exec.Command("iptables", "-t", "nat", "-D", "POSTROUTING",
		"-s", cidr, "-o", iface, "-j", "MASQUERADE").Run()
	exec.Command("iptables", "-D", "FORWARD",
		"-i", "tun+", "-o", iface, "-j", "ACCEPT").Run()
	exec.Command("iptables", "-D", "FORWARD",
		"-i", iface, "-o", "tun+", "-m", "state",
		"--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()
}

// networkToCIDR 将 network+netmask 转为 CIDR
func networkToCIDR(network, netmask string) string {
	parts := strings.Split(netmask, ".")
	if len(parts) != 4 {
		return network + "/24"
	}
	bits := 0
	for _, p := range parts {
		n, _ := strconv.Atoi(p)
		for n > 0 {
			bits += n & 1
			n >>= 1
		}
	}
	return fmt.Sprintf("%s/%d", network, bits)
}

// containerRuntime 自动检测 docker 或 podman
func containerRuntime() string {
	for _, rt := range []string{"docker", "podman"} {
		if out, err := exec.Command(rt, "version", "--format", "{{.Client.Version}}").Output(); err == nil && len(out) > 0 {
			return rt
		}
	}
	return "docker"
}

// ListServers 获取服务端列表并填充 CA 过期时间
func (s *ServerService) ListServers() ([]model.ServerInstance, error) {
	servers, err := s.Repo.List()
	if err != nil {
		return nil, err
	}
	
	// 填充 CA 过期时间
	for i := range servers {
		if servers[i].ConfigPath != "" && servers[i].CAExpiry.IsZero() {
			instanceDir := filepath.Dir(filepath.Dir(servers[i].ConfigPath))
			caPath := filepath.Join(instanceDir, "pki", "ca.crt")
			if expiry, err := openvpn.GetCertExpiry(caPath); err == nil {
				servers[i].CAExpiry = expiry
				s.Repo.Update(&servers[i])
			}
		}
	}
	
	return servers, nil
}

// containerName 返回实例对应的容器名
func containerName(instanceName string) string {
	return "ovpn-" + instanceName
}

// StartServer 用容器启动 OpenVPN（host 网络）
func (s *ServerService) StartServer(id uint) error {
	instance, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	// 配置宿主机网络转发规则
	if err := setupHostNetwork(instance.Network, instance.Netmask); err != nil {
		return fmt.Errorf("setup host network: %w", err)
	}

	instanceDir := filepath.Dir(filepath.Dir(instance.ConfigPath))
	cname := containerName(instance.Name)
	rt := containerRuntime()

	// 先删除可能残留的同名容器
	exec.Command(rt, "rm", "-f", cname).Run()

	// 获取项目根目录和数据库路径
	workDir, _ := os.Getwd()
	projectRoot := filepath.Dir(workDir) // backend 的父目录
	scriptsDir := filepath.Join(projectRoot, "scripts")
	dbPath := filepath.Join(workDir, "ovpn_admin.db")
	
	args := []string{
		"run", "-d",
		"--name", cname,
		"--network", "host",
		"--cap-add=NET_ADMIN",
		"--device=/dev/net/tun",
		"-v", fmt.Sprintf("%s:/etc/openvpn", instanceDir),
		"-v", fmt.Sprintf("%s:/app/scripts:ro", scriptsDir),
		"-v", fmt.Sprintf("%s:/app/ovpn_admin.db:ro", dbPath),
		"-v", "/etc/localtime:/etc/localtime:ro",
		"-e", "OVPN_DB_PATH=/app/ovpn_admin.db",
		"-e", "TZ=Asia/Shanghai",
		s.ovpnImage,
	}

	out, err := exec.Command(rt, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s run failed: %w\nCommand: %s %v\nOutput: %s", rt, err, rt, args, string(out))
	}

	// 等待容器启动并检查状态
	time.Sleep(2 * time.Second)
	
	// 检查容器是否真正运行
	statusOut, err := exec.Command(rt, "inspect", "--format", "{{.State.Status}}", cname).Output()
	if err != nil {
		logs, logErr := exec.Command(rt, "logs", cname).CombinedOutput()
		exec.Command(rt, "rm", "-f", cname).Run()
		if logErr != nil {
			return fmt.Errorf("container %s failed to start and failed to get logs: %v", cname, logErr)
		}
		return fmt.Errorf("container %s failed to start:\n%s", cname, string(logs))
	}
	
	status := strings.TrimSpace(string(statusOut))
	if status != "running" {
		logs, logErr := exec.Command(rt, "logs", cname).CombinedOutput()
		exec.Command(rt, "rm", "-f", cname).Run()
		if logErr != nil {
			return fmt.Errorf("container %s exited with status %s, failed to get logs: %v", cname, status, logErr)
		}
		return fmt.Errorf("container %s exited with status %s:\n%s", cname, status, string(logs))
	}

	// 获取 OpenVPN 版本
	versionOut, err := exec.Command(rt, "exec", cname, "openvpn", "--version").CombinedOutput()
	if err == nil {
		// 解析版本号，格式如: "OpenVPN 2.6.8 x86_64-pc-linux-gnu ..."
		lines := strings.Split(string(versionOut), "\n")
		if len(lines) > 0 {
			fields := strings.Fields(lines[0])
			if len(fields) >= 2 {
				instance.Version = fields[1]
			}
		}
	}

	instance.Status = "running"
	return s.Repo.Update(instance)
}

// StopServer 停止并移除容器
func (s *ServerService) StopServer(id uint) error {
	instance, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	rt := containerRuntime()
	cname := containerName(instance.Name)
	exec.Command(rt, "stop", cname).Run()
	exec.Command(rt, "rm", cname).Run()

	cleanupHostNetwork(instance.Network, instance.Netmask)

	instance.Status = "stopped"
	return s.Repo.Update(instance)
}

// UpdateServerConfig 更新服务端配置
func (s *ServerService) UpdateServerConfig(id uint, req *UpdateServerConfigRequest) error {
	instance, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	// 如果提供了原始配置，直接写入
	if req.RawConfig != "" {
		if err := os.WriteFile(instance.ConfigPath, []byte(req.RawConfig), 0644); err != nil {
			return fmt.Errorf("write config: %w", err)
		}
	} else {
		// 重新生成配置文件
		configParams := openvpn.ServerConfigParams{
			Port:            req.Port,
			Protocol:        req.Protocol,
			Network:         instance.Network,
			Netmask:         instance.Netmask,
			DNS:             req.DNS,
			Routes:          req.Routes,
			Cipher:          req.Cipher,
			Auth:            req.Auth,
			MgmtHost:        instance.MgmtHost,
			MgmtPort:        instance.MgmtPort,
			CAPath:          "/etc/openvpn/pki/ca.crt",
			CertPath:        "/etc/openvpn/pki/issued/" + instance.Name + "-server.crt",
			KeyPath:         "/etc/openvpn/pki/private/" + instance.Name + "-server.key",
			DHPath:          "/etc/openvpn/pki/dh.pem",
			TLSAuthPath:     "/etc/openvpn/config/ta.key",
			CRLPath:         "/etc/openvpn/pki/crl.pem",
			ClientConfigDir: "/etc/openvpn/ccd",
			LogPath:         "/etc/openvpn/log/openvpn.log",
			StatusPath:      "/etc/openvpn/log/status.log",
			Compression:     req.Compression,
			MaxClients:      req.MaxClients,
			TLSVersionMin:   req.TLSVersionMin,
			RedirectGateway: req.RedirectGateway,
			ClientToClient:  req.ClientToClient,
			DuplicateCN:     req.DuplicateCN,
			IPv6Network:     req.IPv6Network,
		}
		
		if err := s.configGen.GenerateServerConfig(configParams, instance.ConfigPath); err != nil {
			return fmt.Errorf("generate config: %w", err)
		}
	}

	// 更新数据库
	dnsJSON, _ := json.Marshal(req.DNS)
	routesJSON, _ := json.Marshal(req.Routes)
	instance.PublicAddr = req.PublicAddr
	instance.Protocol = req.Protocol
	instance.Port = req.Port
	instance.DNS = string(dnsJSON)
	instance.Routes = string(routesJSON)
	instance.Cipher = req.Cipher
	instance.Auth = req.Auth
	instance.Compression = req.Compression
	instance.MaxClients = req.MaxClients
	instance.TLSVersionMin = req.TLSVersionMin
	instance.RedirectGateway = req.RedirectGateway
	instance.ClientToClient = req.ClientToClient
	instance.DuplicateCN = req.DuplicateCN
	instance.IPv6Network = req.IPv6Network

	return s.Repo.Update(instance)
}

// GetServerConfig 获取服务端配置文件内容
func (s *ServerService) GetServerConfig(id uint) (string, error) {
	instance, err := s.Repo.GetByID(id)
	if err != nil {
		return "", err
	}
	
	data, err := os.ReadFile(instance.ConfigPath)
	if err != nil {
		return "", fmt.Errorf("read config: %w", err)
	}
	
	return string(data), nil
}

// DeleteServer 停止容器并删除数据
func (s *ServerService) DeleteServer(id uint) error {
	instance, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	rt := containerRuntime()
	cname := containerName(instance.Name)
	exec.Command(rt, "stop", cname).Run()
	exec.Command(rt, "rm", cname).Run()

	cleanupHostNetwork(instance.Network, instance.Netmask)

	if instance.ConfigPath != "" {
		instanceDir := filepath.Dir(filepath.Dir(instance.ConfigPath))
		os.RemoveAll(instanceDir)
	}

	return s.Repo.Delete(id)
}

type InitServerRequest struct {
	Name            string   `json:"name"`
	BaseDir         string   `json:"base_dir"`
	EasyRSAPath     string   `json:"easy_rsa_path"`
	PublicAddr      string   `json:"public_addr"`      // 公网地址（客户端连接用）
	Port            int      `json:"port"`
	Protocol        string   `json:"protocol"`
	Network         string   `json:"network"`
	Netmask         string   `json:"netmask"`
	DNS             []string `json:"dns"`
	Routes          []string `json:"routes"`
	Cipher          string   `json:"cipher"`
	Auth            string   `json:"auth"`
	MgmtPort        int      `json:"mgmt_port"`
	Compression     string   `json:"compression"`
	MaxClients      int      `json:"max_clients"`
	DHKeySize       int      `json:"dh_key_size"`        // DH 密钥长度: 2048/4096
	TLSVersionMin   string   `json:"tls_version_min"`    // 最低 TLS 版本: 1.2/1.3
	RedirectGateway bool     `json:"redirect_gateway"`   // 推送默认网关
	ClientToClient  bool     `json:"client_to_client"`   // 客户端间通信
	DuplicateCN     bool     `json:"duplicate_cn"`       // 允许证书重复连接
	IPv6Network     string   `json:"ipv6_network"`       // IPv6 网络，如 fd00::/64
	CAExpireDays    int      `json:"ca_expire_days"`     // CA 证书有效期(天)，默认 3650
}

type UpdateServerConfigRequest struct {
	PublicAddr      string   `json:"public_addr"`
	Protocol        string   `json:"protocol"`
	Port            int      `json:"port"`
	DNS             []string `json:"dns"`
	Routes          []string `json:"routes"`
	Cipher          string   `json:"cipher"`
	Auth            string   `json:"auth"`
	Compression     string   `json:"compression"`
	MaxClients      int      `json:"max_clients"`
	TLSVersionMin   string   `json:"tls_version_min"`
	RedirectGateway bool     `json:"redirect_gateway"`
	ClientToClient  bool     `json:"client_to_client"`
	DuplicateCN     bool     `json:"duplicate_cn"`
	IPv6Network     string   `json:"ipv6_network"`
	RawConfig       string   `json:"raw_config,omitempty"`
}


// getManagementClient 获取或创建 Management 客户端
func (s *ServerService) getManagementClient(serverID uint) (*openvpn.ManagementClient, error) {
	s.mgmtMu.RLock()
	client, exists := s.mgmtClients[serverID]
	s.mgmtMu.RUnlock()
	
	if exists {
		return client, nil
	}
	
	// 获取服务端实例
	instance, err := s.Repo.GetByID(serverID)
	if err != nil {
		return nil, err
	}
	
	if instance.Status != "running" {
		return nil, fmt.Errorf("server not running")
	}
	
	// 创建新客户端
	client = openvpn.NewManagementClient(instance.MgmtHost, instance.MgmtPort)
	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("connect to management interface: %w", err)
	}
	
	s.mgmtMu.Lock()
	s.mgmtClients[serverID] = client
	s.mgmtMu.Unlock()
	
	return client, nil
}

// GetOnlineClients 获取在线客户端列表
func (s *ServerService) GetOnlineClients(serverID uint) ([]map[string]interface{}, error) {
	client, err := s.getManagementClient(serverID)
	if err != nil {
		return nil, err
	}
	
	status, err := client.GetStatus()
	if err != nil {
		return nil, err
	}
	
	return openvpn.ParseStatusOutput(status), nil
}

// KickClient 强制断开客户端
func (s *ServerService) KickClient(serverID uint, username string) error {
	client, err := s.getManagementClient(serverID)
	if err != nil {
		return err
	}
	
	return client.KillClient(username)
}
