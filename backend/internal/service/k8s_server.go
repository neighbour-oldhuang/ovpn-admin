package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ovpn-admin/internal/model"
	"ovpn-admin/internal/openvpn"
	"ovpn-admin/internal/repository"

	"gorm.io/gorm"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type K8sServerService struct {
	db           *gorm.DB
	k8sClient    *kubernetes.Clientset
	pkiManager   *openvpn.PKIManager
	subnetMu     sync.Mutex
	portMu       sync.Mutex
	statusCache  map[uint]*K8sServerStatus
	cacheMu      sync.RWMutex
}

type K8sServerStatus struct {
	Pods          []PodStatus `json:"pods"`
	TotalClients  int         `json:"total_clients"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type PodStatus struct {
	Name          string `json:"name"`
	Status        string `json:"status"`
	OnlineClients int    `json:"online_clients"`
}

func NewK8sServerService(db *gorm.DB, pkiManager *openvpn.PKIManager, kubeconfig string) (*K8sServerService, error) {
	var config *rest.Config
	var err error
	
	if kubeconfig != "" {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	} else {
		config, err = rest.InClusterConfig()
	}
	if err != nil {
		return nil, err
	}
	
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	
	svc := &K8sServerService{
		db:          db,
		k8sClient:   clientset,
		pkiManager:  pkiManager,
		statusCache: make(map[uint]*K8sServerStatus),
	}
	
	// 启动状态收集协程
	go svc.collectStatusPeriodically()
	
	return svc, nil
}

// parseResources 解析资源配置 JSON
func parseResources(resourcesJSON string) corev1.ResourceRequirements {
	if resourcesJSON == "" {
		// 默认资源配置：请求 100m CPU + 200Mi 内存，限制 1核1GB
		return corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("100m"),
				corev1.ResourceMemory: resource.MustParse("200Mi"),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("1"),
				corev1.ResourceMemory: resource.MustParse("1Gi"),
			},
		}
	}
	
	var resources corev1.ResourceRequirements
	if err := json.Unmarshal([]byte(resourcesJSON), &resources); err != nil {
		// 解析失败，返回默认值
		return corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("100m"),
				corev1.ResourceMemory: resource.MustParse("200Mi"),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("1"),
				corev1.ResourceMemory: resource.MustParse("1Gi"),
			},
		}
	}
	return resources
}

// AllocateSubnet 分配 26 位掩码子网
func (s *K8sServerService) AllocateSubnet() (string, string, error) {
	s.subnetMu.Lock()
	defer s.subnetMu.Unlock()
	
	// 查找已分配的子网
	var allocations []model.SubnetAllocation
	s.db.Where("allocated = ?", true).Find(&allocations)
	
	usedNetworks := make(map[string]bool)
	for _, alloc := range allocations {
		usedNetworks[alloc.Network] = true
	}
	
	// 从 10.8.0.0/26 开始分配，每次递增 64 个地址
	for i := 0; i < 1024; i++ { // 最多支持 1024 个实例
		thirdOctet := (i * 64) / 256
		fourthOctet := (i * 64) % 256
		network := fmt.Sprintf("10.8.%d.%d", thirdOctet, fourthOctet)
		
		if !usedNetworks[network] {
			// 分配此子网
			alloc := model.SubnetAllocation{
				Network:   network,
				Allocated: true,
			}
			if err := s.db.Create(&alloc).Error; err != nil {
				return "", "", err
			}
			return network, "255.255.255.192", nil // /26 掩码
		}
	}
	
	return "", "", fmt.Errorf("no available subnet")
}

// AllocatePort 分配端口
func (s *K8sServerService) AllocatePort(portType string) (int, error) {
	s.portMu.Lock()
	defer s.portMu.Unlock()
	
	var allocations []model.PortAllocation
	s.db.Where("port_type = ? AND allocated = ?", portType, true).Find(&allocations)
	
	usedPorts := make(map[int]bool)
	for _, alloc := range allocations {
		usedPorts[alloc.Port] = true
	}
	
	var startPort int
	if portType == "service" {
		startPort = 31194
	} else {
		startPort = 7505
	}
	
	for i := 0; i < 1000; i++ {
		port := startPort + i
		if !usedPorts[port] {
			// 先尝试查找是否已存在
			var existing model.PortAllocation
			err := s.db.Where("port = ? AND port_type = ?", port, portType).First(&existing).Error
			if err == nil {
				// 已存在，标记为已分配
				existing.Allocated = true
				if err := s.db.Save(&existing).Error; err != nil {
					return 0, err
				}
				return port, nil
			}
			
			// 不存在，创建新记录
			alloc := model.PortAllocation{
				Port:      port,
				PortType:  portType,
				Allocated: true,
			}
			if err := s.db.Create(&alloc).Error; err != nil {
				// 如果创建失败（可能是并发导致），继续尝试下一个端口
				continue
			}
			return port, nil
		}
	}
	
	return 0, fmt.Errorf("no available port")
}

// InitializeServer 初始化 K8s 服务实例
func (s *K8sServerService) InitializeServer(req *InitK8sServerRequest) (*model.K8sServerInstance, error) {
	// 使用请求中的端口，如果未指定则使用默认值
	servicePort := req.ServicePort
	if servicePort == 0 {
		servicePort = 1194 // OpenVPN 默认端口
	}
	
	// 使用用户指定的子网，如果未指定则自动分配
	network := req.Network
	netmask := req.Netmask
	if network == "" {
		var err error
		network, netmask, err = s.AllocateSubnet()
		if err != nil {
			return nil, fmt.Errorf("allocate subnet: %w", err)
		}
	} else {
		// 用户指定了子网，需要记录分配
		alloc := model.SubnetAllocation{
			Network:   network,
			Allocated: true,
		}
		s.db.Create(&alloc)
	}
	
	instance := &model.K8sServerInstance{
		Name:        req.Name,
		Namespace:   req.Namespace,
		PublicAddr:  req.PublicAddr,
		Network:     network,
		Netmask:     netmask,
		ServicePort: servicePort,
		MgmtPort:    7505, // 固定使用默认 management 端口
		Protocol:    req.Protocol,
		Replicas:    req.Replicas,
		Status:      "stopped",
		InitStatus:  "pending",
		InitLog:     "等待初始化...",
		DNS:         mustMarshal(req.DNS),
		Routes:      mustMarshal(req.Routes),
		Cipher:      req.Cipher,
		Auth:        req.Auth,
		Compression: req.Compression,
		MaxClients:  req.MaxClients,
		TLSVersionMin: req.TLSVersionMin,
		RedirectGateway: req.RedirectGateway,
		ClientToClient: req.ClientToClient,
		DuplicateCN: req.DuplicateCN,
		Resources:   req.Resources,
		ServiceType: req.ServiceType,
		ServiceAnnotations: mustMarshal(req.ServiceAnnotations),
		ServiceLabels: mustMarshal(req.ServiceLabels),
		CAExpireDays: req.CAExpireDays,
	}
	
	if err := s.db.Create(instance).Error; err != nil {
		return nil, err
	}
	
	// 后台初始化
	go s.doInit(instance, req)
	
	return instance, nil
}

func (s *K8sServerService) doInit(instance *model.K8sServerInstance, req *InitK8sServerRequest) {
	log := func(msg string) {
		instance.InitLog += "\n" + msg
		instance.UpdatedAt = time.Now()
		s.db.Save(instance)
	}
	
	fail := func(err error) {
		instance.InitStatus = "error"
		instance.InitLog += "\n❌ " + err.Error()
		s.db.Save(instance)
	}
	
	instance.InitStatus = "running"
	s.db.Save(instance)
	
	// 生成 PKI
	log("⏳ 生成 CA 证书...")
	pki := s.pkiManager
	if err := pki.InitPKI(); err != nil {
		fail(err)
		return
	}
	
	if err := pki.BuildCA(instance.Name); err != nil {
		fail(err)
		return
	}
	
	log("⏳ 生成服务端证书...")
	if err := pki.GenServerCert(instance.Name + "-server"); err != nil {
		fail(err)
		return
	}
	
	log("⏳ 生成 DH 参数...")
	if err := pki.GenDH(); err != nil {
		fail(err)
		return
	}
	
	log("⏳ 生成 TLS-Auth 密钥...")
	configDir := filepath.Join(filepath.Dir(pki.GetCAPath()), "..", "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fail(fmt.Errorf("创建配置目录失败: %w", err))
		return
	}
	tlsAuthPath := filepath.Join(configDir, "ta.key")
	if err := pki.GenTLSAuth(tlsAuthPath); err != nil {
		fail(err)
		return
	}
	
	// 读取证书内容存入数据库
	caCert, _ := os.ReadFile(pki.GetCAPath())
	caKey, _ := os.ReadFile(filepath.Join(filepath.Dir(pki.GetCAPath()), "private", "ca.key"))
	serverCert, _ := os.ReadFile(pki.GetCertPath(instance.Name + "-server"))
	serverKey, _ := os.ReadFile(pki.GetKeyPath(instance.Name + "-server"))
	dhParams, _ := os.ReadFile(filepath.Join(filepath.Dir(pki.GetCAPath()), "dh.pem"))
	tlsAuthKey, _ := os.ReadFile(tlsAuthPath)
	
	instance.CACert = string(caCert)
	instance.CAKey = string(caKey)
	instance.ServerCert = string(serverCert)
	instance.ServerKey = string(serverKey)
	instance.DHParams = string(dhParams)
	instance.TLSAuthKey = string(tlsAuthKey)
	
	// 生成初始 CRL（空的吊销列表）
	log("⏳ 生成 CRL...")
	if err := pki.GenCRL(); err != nil {
		fail(fmt.Errorf("生成 CRL 失败: %w", err))
		return
	}
	crlData, _ := os.ReadFile(filepath.Join(filepath.Dir(pki.GetCAPath()), "crl.pem"))
	instance.CRL = string(crlData)
	
	if caExpiry, err := openvpn.GetCertExpiry(pki.GetCAPath()); err == nil {
		instance.CAExpiry = caExpiry
	}
	
	// 不在初始化时创建 K8s 资源，等待用户点击启动按钮
	instance.InitStatus = "done"
	instance.InitLog += "\n✅ 初始化完成！请点击启动按钮启动服务。"
	s.db.Save(instance)
}

func (s *K8sServerService) createK8sResources(instance *model.K8sServerInstance) error {
	ctx := context.Background()
	
	// 创建 Namespace (如果不存在)
	_, err := s.k8sClient.CoreV1().Namespaces().Get(ctx, instance.Namespace, metav1.GetOptions{})
	if err != nil {
		// Namespace 不存在，创建它
		ns := &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: instance.Namespace,
			},
		}
		if _, err := s.k8sClient.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{}); err != nil {
			return fmt.Errorf("创建 Namespace 失败: %w", err)
		}
	}
	
	// 创建 ConfigMap 存储证书
	if err := s.createCertConfigMap(ctx, instance); err != nil {
		return fmt.Errorf("创建证书 ConfigMap 失败: %w", err)
	}
	
	// 创建空的 CCD ConfigMap
	if err := s.createCCDConfigMap(ctx, instance); err != nil {
		return fmt.Errorf("创建 CCD ConfigMap 失败: %w", err)
	}
	
	// 创建 Deployment
	if err := s.createStatefulSet(ctx, instance); err != nil {
		return fmt.Errorf("创建 Deployment 失败: %w", err)
	}
	
	return nil
}

func (s *K8sServerService) createCCDConfigMap(ctx context.Context, instance *model.K8sServerInstance) error {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("openvpn-%s-ccd", instance.Name),
			Namespace: instance.Namespace,
		},
		Data: map[string]string{},
	}
	
	_, err := s.k8sClient.CoreV1().ConfigMaps(instance.Namespace).Create(ctx, cm, metav1.CreateOptions{})
	return err
}

func (s *K8sServerService) createCertConfigMap(ctx context.Context, instance *model.K8sServerInstance) error {
	// 生成 OpenVPN 配置文件
	serverConfig := fmt.Sprintf(`port %d
proto %s
dev tun
topology subnet
ca /etc/openvpn/pki/ca.crt
cert /etc/openvpn/pki/server.crt
key /etc/openvpn/pki/server.key
dh /etc/openvpn/pki/dh.pem
tls-auth /etc/openvpn/pki/ta.key 0
crl-verify /etc/openvpn/pki/crl.pem
cipher %s
auth %s
server 10.8.0.0 255.255.255.0
client-config-dir /etc/openvpn/ccd
keepalive 10 120
persist-key
persist-tun
status /var/log/openvpn-status.log
verb 3
`, instance.ServicePort, instance.Protocol, instance.Cipher, instance.Auth)

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("openvpn-%s-certs", instance.Name),
			Namespace: instance.Namespace,
		},
		Data: map[string]string{
			"ca.crt":       instance.CACert,
			"server.crt":   instance.ServerCert,
			"server.key":   instance.ServerKey,
			"dh.pem":       instance.DHParams,
			"ta.key":       instance.TLSAuthKey,
			"crl.pem":      instance.CRL, // 初始 CRL（可能为空）
			"server.conf":  serverConfig,
		},
	}
	
	_, err := s.k8sClient.CoreV1().ConfigMaps(instance.Namespace).Create(ctx, cm, metav1.CreateOptions{})
	return err
}

func (s *K8sServerService) createStatefulSet(ctx context.Context, instance *model.K8sServerInstance) error {
	replicas := int32(instance.Replicas)
	
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("openvpn-%s", instance.Name),
			Namespace: instance.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app":      "openvpn",
					"instance": instance.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app":      "openvpn",
						"instance": instance.Name,
					},
				},
				Spec: corev1.PodSpec{
					DNSPolicy: corev1.DNSDefault,
					Containers: []corev1.Container{
						{
							Name:  "openvpn",
							Image: "cir-p-main.erp.cn/devops/openvpn:latest",
							SecurityContext: &corev1.SecurityContext{
								Privileged: func() *bool { b := true; return &b }(),
								Capabilities: &corev1.Capabilities{
									Add: []corev1.Capability{"NET_ADMIN"},
								},
							},
							Command: []string{
								"sh",
								"-c",
								"mkdir -p /dev/net && (mknod /dev/net/tun c 10 200 2>/dev/null || true) && chmod 600 /dev/net/tun && openvpn --config /etc/openvpn/config/server.conf --management 0.0.0.0 7505",
							},
							Ports: []corev1.ContainerPort{
								{
									Name:          "openvpn",
									ContainerPort: int32(instance.ServicePort),
									Protocol:      corev1.Protocol(strings.ToUpper(instance.Protocol)),
								},
								{
									Name:          "management",
									ContainerPort: 7505,
									Protocol:      corev1.ProtocolTCP,
								},
							},
							Env: []corev1.EnvVar{
								{Name: "SERVER_ID", Value: fmt.Sprintf("%d", instance.ID)},
								{Name: "OPERATOR_API", Value: "http://ovpn-admin-operator.ovpn-admin:8080"},
								{Name: "SERVICE_PORT", Value: fmt.Sprintf("%d", instance.ServicePort)},
								{Name: "PROTOCOL", Value: instance.Protocol},
								{Name: "CIPHER", Value: instance.Cipher},
								{Name: "AUTH", Value: instance.Auth},
							},
							Resources: parseResources(instance.Resources),
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "certs",
									MountPath: "/etc/openvpn/pki",
								},
								{
									Name:      "config",
									MountPath: "/etc/openvpn/config",
								},
								{
									Name:      "ccd",
									MountPath: "/etc/openvpn/ccd",
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "certs",
							VolumeSource: corev1.VolumeSource{
								ConfigMap: &corev1.ConfigMapVolumeSource{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: fmt.Sprintf("openvpn-%s-certs", instance.Name),
									},
									Items: []corev1.KeyToPath{
										{Key: "ca.crt", Path: "ca.crt"},
										{Key: "server.crt", Path: "server.crt"},
										{Key: "server.key", Path: "server.key"},
										{Key: "dh.pem", Path: "dh.pem"},
										{Key: "ta.key", Path: "ta.key"},
										{Key: "crl.pem", Path: "crl.pem"},
									},
								},
							},
						},
						{
							Name: "config",
							VolumeSource: corev1.VolumeSource{
								ConfigMap: &corev1.ConfigMapVolumeSource{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: fmt.Sprintf("openvpn-%s-certs", instance.Name),
									},
									Items: []corev1.KeyToPath{
										{Key: "server.conf", Path: "server.conf"},
									},
								},
							},
						},
						{
							Name: "ccd",
							VolumeSource: corev1.VolumeSource{
								ConfigMap: &corev1.ConfigMapVolumeSource{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: fmt.Sprintf("openvpn-%s-ccd", instance.Name),
									},
									Optional: func() *bool { b := true; return &b }(),
								},
							},
						},
					},
				},
			},
		},
	}
	
	_, err := s.k8sClient.AppsV1().Deployments(instance.Namespace).Create(ctx, deployment, metav1.CreateOptions{})
	return err
}

func (s *K8sServerService) collectStatusPeriodically() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		var instances []model.K8sServerInstance
		s.db.Find(&instances)
		
		for _, inst := range instances {
			status := s.collectInstanceStatus(&inst)
			s.cacheMu.Lock()
			s.statusCache[inst.ID] = status
			s.cacheMu.Unlock()
		}
	}
}

func (s *K8sServerService) collectInstanceStatus(instance *model.K8sServerInstance) *K8sServerStatus {
	ctx := context.Background()
	
	// 获取 Deployment 的 Pods
	pods, err := s.k8sClient.CoreV1().Pods(instance.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("app=openvpn,instance=%s", instance.Name),
	})
	
	status := &K8sServerStatus{
		UpdatedAt: time.Now(),
	}
	
	if err != nil {
		return status
	}
	
	totalClients := 0
	for _, pod := range pods.Items {
		podStatus := PodStatus{
			Name:   pod.Name,
			Status: string(pod.Status.Phase),
		}
		
		// 如果 Pod 正在运行，连接管理端口获取客户端数
		if pod.Status.Phase == corev1.PodRunning && pod.Status.PodIP != "" {
			client := openvpn.NewManagementClient(pod.Status.PodIP, instance.MgmtPort)
			if err := client.Connect(); err == nil {
				if statusOutput, err := client.GetStatus(); err == nil {
					clients := openvpn.ParseStatusOutput(statusOutput)
					podStatus.OnlineClients = len(clients)
				}
				client.Close()
			}
		}
		
		totalClients += podStatus.OnlineClients
		status.Pods = append(status.Pods, podStatus)
	}
	
	status.TotalClients = totalClients
	return status
}

func (s *K8sServerService) ListServers() ([]model.K8sServerInstance, error) {
	var servers []model.K8sServerInstance
	if err := s.db.Find(&servers).Error; err != nil {
		return nil, err
	}
	return servers, nil
}

func (s *K8sServerService) GetServer(id uint) (*model.K8sServerInstance, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, id).Error; err != nil {
		return nil, err
	}
	return &server, nil
}

func (s *K8sServerService) DeleteServer(id uint) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, id).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	
	// 删除 K8s 资源
	deploymentName := fmt.Sprintf("openvpn-%s", server.Name)
	
	// 删除 Deployment
	s.k8sClient.AppsV1().Deployments(server.Namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})
	
	// 删除 ConfigMaps
	s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Delete(ctx, fmt.Sprintf("openvpn-%s-certs", server.Name), metav1.DeleteOptions{})
	s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Delete(ctx, fmt.Sprintf("openvpn-%s-ccd", server.Name), metav1.DeleteOptions{})
	
	// 删除 Services (如果有)
	services, _ := s.k8sClient.CoreV1().Services(server.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("instance=%s", server.Name),
	})
	for _, svc := range services.Items {
		s.k8sClient.CoreV1().Services(server.Namespace).Delete(ctx, svc.Name, metav1.DeleteOptions{})
	}
	
	// 检查 namespace 是否还有其他 VPN 服务实例
	var count int64
	s.db.Model(&model.K8sServerInstance{}).Where("namespace = ? AND id != ?", server.Namespace, id).Count(&count)
	
	// 如果没有其他实例，删除整个 namespace
	if count == 0 {
		s.k8sClient.CoreV1().Namespaces().Delete(ctx, server.Namespace, metav1.DeleteOptions{})
	}
	
	// 释放子网
	if server.Network != "" {
		s.db.Model(&model.SubnetAllocation{}).Where("network = ?", server.Network).Update("allocated", false)
	}
	
	// 释放端口
	s.db.Model(&model.PortAllocation{}).Where("server_id = ?", id).Update("allocated", false)
	
	// 删除服务器记录
	return s.db.Delete(&server).Error
}

func (s *K8sServerService) GetServerStatus(id uint) (*K8sServerStatus, error) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	
	status, ok := s.statusCache[id]
	if !ok {
		return &K8sServerStatus{}, nil
	}
	return status, nil
}

func (s *K8sServerService) ScaleServer(id uint, replicas int) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, id).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	deploymentName := fmt.Sprintf("openvpn-%s", server.Name)
	
	// 更新 Deployment replicas
	deployment, err := s.k8sClient.AppsV1().Deployments(server.Namespace).Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return err
	}
	
	replicas32 := int32(replicas)
	deployment.Spec.Replicas = &replicas32
	
	if _, err := s.k8sClient.AppsV1().Deployments(server.Namespace).Update(ctx, deployment, metav1.UpdateOptions{}); err != nil {
		return err
	}
	
	server.Replicas = replicas
	return s.db.Save(&server).Error
}

func (s *K8sServerService) StartServer(id uint) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, id).Error; err != nil {
		return err
	}
	
	// 创建 K8s 资源（ConfigMap 和 StatefulSet）
	if err := s.createK8sResources(&server); err != nil {
		return fmt.Errorf("创建 K8s 资源失败: %w", err)
	}
	
	server.Status = "running"
	return s.db.Save(&server).Error
}

// AllocateSubnetForServer Pod 启动时申请子网
func (s *K8sServerService) AllocateSubnetForServer(serverID uint) (string, string, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return "", "", err
	}
	
	// 如果已经分配过，直接返回
	if server.Network != "" {
		return server.Network, server.Netmask, nil
	}
	
	// 分配新子网
	network, netmask, err := s.AllocateSubnet()
	if err != nil {
		return "", "", err
	}
	
	// 更新数据库
	server.Network = network
	server.Netmask = netmask
	s.db.Save(&server)
	
	return network, netmask, nil
}

// AllocateMgmtPortForServer Pod 启动时申请管理端口
func (s *K8sServerService) AllocateMgmtPortForServer(serverID uint) (int, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return 0, err
	}
	
	// 如果已经分配过，直接返回
	if server.MgmtPort != 0 {
		return server.MgmtPort, nil
	}
	
	// 分配新端口
	port, err := s.AllocatePort("mgmt")
	if err != nil {
		return 0, err
	}
	
	// 更新数据库
	server.MgmtPort = port
	s.db.Save(&server)
	
	return port, nil
}

// GetServerCerts 获取服务器证书
func (s *K8sServerService) GetServerCerts(serverID uint) (map[string]string, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return nil, err
	}
	
	return map[string]string{
		"ca_cert":       server.CACert,
		"ca_key":        server.CAKey,
		"server_cert":   server.ServerCert,
		"server_key":    server.ServerKey,
		"dh_params":     server.DHParams,
		"tls_auth_key":  server.TLSAuthKey,
		"crl":           server.CRL,
	}, nil
}

// GetServiceExternalIP 获取 Service 的外部 IP
func (s *K8sServerService) GetServiceExternalIP(namespace, serviceName string) (string, error) {
	ctx := context.Background()
	svc, err := s.k8sClient.CoreV1().Services(namespace).Get(ctx, serviceName, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	
	if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
		if len(svc.Status.LoadBalancer.Ingress) > 0 {
			if svc.Status.LoadBalancer.Ingress[0].IP != "" {
				return svc.Status.LoadBalancer.Ingress[0].IP, nil
			}
			if svc.Status.LoadBalancer.Ingress[0].Hostname != "" {
				return svc.Status.LoadBalancer.Ingress[0].Hostname, nil
			}
		}
	} else if svc.Spec.Type == corev1.ServiceTypeNodePort {
		// 返回任意节点 IP
		nodes, err := s.k8sClient.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 1})
		if err == nil && len(nodes.Items) > 0 {
			for _, addr := range nodes.Items[0].Status.Addresses {
				if addr.Type == corev1.NodeExternalIP {
					return addr.Address, nil
				}
			}
		}
	}
	
	return "", fmt.Errorf("external IP not available")
}

// 客户端管理方法
func (s *K8sServerService) CreateClient(req *CreateK8sClientRequest) (*model.Client, error) {
	clientSvc := NewK8sClientService(
		repository.NewClientRepository(s.db),
		repository.NewK8sServerRepository(s.db),
		s,
	)
	client, err := clientSvc.CreateClient(req)
	if err != nil {
		return nil, err
	}
	
	// 更新 ConfigMap
	s.UpdateClientConfigMap(req.K8sServerID)
	
	return client, nil
}

func (s *K8sServerService) ListClients(k8sServerID uint) ([]*model.Client, error) {
	clientSvc := NewK8sClientService(
		repository.NewClientRepository(s.db),
		repository.NewK8sServerRepository(s.db),
		s,
	)
	return clientSvc.ListClients(k8sServerID)
}

func (s *K8sServerService) GenerateClientConfig(clientID uint) (string, error) {
	clientSvc := NewK8sClientService(
		repository.NewClientRepository(s.db),
		repository.NewK8sServerRepository(s.db),
		s,
	)
	return clientSvc.GenerateClientConfig(clientID)
}

func (s *K8sServerService) RevokeClient(clientID uint) error {
	clientSvc := NewK8sClientService(
		repository.NewClientRepository(s.db),
		repository.NewK8sServerRepository(s.db),
		s,
	)
	
	// 获取客户端信息
	client, err := repository.NewClientRepository(s.db).GetByID(clientID)
	if err != nil {
		return err
	}
	
	if err := clientSvc.RevokeClient(clientID); err != nil {
		return err
	}
	
	// 更新 ConfigMap
	if client.K8sServerID != nil {
		s.UpdateClientConfigMap(*client.K8sServerID)
	}
	
	return nil
}

// DeleteClient 删除客户端
func (s *K8sServerService) DeleteClient(clientID uint) error {
	repo := repository.NewClientRepository(s.db)
	
	// 获取客户端信息
	client, err := repo.GetByID(clientID)
	if err != nil {
		return err
	}
	
	// 删除客户端
	if err := repo.Delete(clientID); err != nil {
		return err
	}
	
	// 更新 ConfigMap
	if client.K8sServerID != nil {
		s.UpdateClientConfigMap(*client.K8sServerID)
	}
	
	return nil
}

// GetClientConfigs 获取所有客户端的 CCD 配置（用于 Pod 启动时加载）
func (s *K8sServerService) GetClientConfigs(k8sServerID uint) (map[string]string, error) {
	var clients []*model.Client
	if err := s.db.Where("k8s_server_id = ? AND enabled = ? AND revoked = ?", k8sServerID, true, false).Find(&clients).Error; err != nil {
		return nil, err
	}
	
	configs := make(map[string]string)
	for _, client := range clients {
		if client.CCDConfig != "" {
			configs[client.Username] = client.CCDConfig
		}
	}
	
	return configs, nil
}

// UpdateClientConfigMap 更新客户端配置 ConfigMap
func (s *K8sServerService) UpdateClientConfigMap(k8sServerID uint) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, k8sServerID).Error; err != nil {
		return err
	}
	
	configs, err := s.GetClientConfigs(k8sServerID)
	if err != nil {
		return err
	}
	
	ctx := context.Background()
	cmName := fmt.Sprintf("openvpn-%s-ccd", server.Name)
	
	// 创建或更新 ConfigMap
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cmName,
			Namespace: server.Namespace,
		},
		Data: configs,
	}
	
	_, err = s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		_, err = s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Create(ctx, cm, metav1.CreateOptions{})
	} else {
		_, err = s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Update(ctx, cm, metav1.UpdateOptions{})
	}
	
	if err != nil {
		return err
	}
	
	// 同时更新证书 ConfigMap（包含 CRL）
	if err := s.updateCertConfigMap(ctx, &server); err != nil {
		return err
	}
	
	// 触发 StatefulSet 滚动更新
	return s.triggerRollout(server.Namespace, fmt.Sprintf("openvpn-%s", server.Name))
}

// updateCertConfigMap 更新证书 ConfigMap（包含 CRL）
func (s *K8sServerService) updateCertConfigMap(ctx context.Context, instance *model.K8sServerInstance) error {
	cmName := fmt.Sprintf("openvpn-%s-certs", instance.Name)
	
	cm, err := s.k8sClient.CoreV1().ConfigMaps(instance.Namespace).Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		return err
	}
	
	// 更新 CRL
	if instance.CRL != "" {
		cm.Data["crl.pem"] = instance.CRL
	}
	
	_, err = s.k8sClient.CoreV1().ConfigMaps(instance.Namespace).Update(ctx, cm, metav1.UpdateOptions{})
	return err
}

// triggerRollout 触发 Deployment 滚动更新
func (s *K8sServerService) triggerRollout(namespace, name string) error {
	ctx := context.Background()
	deployment, err := s.k8sClient.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	
	// 更新 Pod template 注解触发滚动更新
	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations = make(map[string]string)
	}
	deployment.Spec.Template.Annotations["ovpn-admin/config-updated"] = time.Now().Format(time.RFC3339)
	
	_, err = s.k8sClient.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	return err
}

// ReloadClientConfigs 通过 management 接口热加载客户端配置（无需重启）
func (s *K8sServerService) ReloadClientConfigs(k8sServerID uint) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, k8sServerID).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	
	// 获取所有 Pod
	pods, err := s.k8sClient.CoreV1().Pods(server.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("app=openvpn,instance=%s", server.Name),
	})
	if err != nil {
		return err
	}
	
	// 对每个 Pod 发送 SIGUSR1 信号（OpenVPN 会重新读取配置）
	for _, pod := range pods.Items {
		if pod.Status.Phase != corev1.PodRunning {
			continue
		}
		
		// 通过 exec 发送信号
		// kubectl exec {pod} -- killall -SIGUSR1 openvpn
		// 注意：这需要 Pod 有 killall 命令，或者使用 management 接口
	}
	
	return nil
}

// CreateService 创建 Service
func (s *K8sServerService) CreateService(k8sServerID uint, req *CreateServiceRequest) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, k8sServerID).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	
	// 解析 annotations
	annotations := make(map[string]string)
	if req.Annotations != "" {
		if err := json.Unmarshal([]byte(req.Annotations), &annotations); err != nil {
			return fmt.Errorf("invalid annotations: %w", err)
		}
	}
	
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:        req.Name,
			Namespace:   server.Namespace,
			Annotations: annotations,
		},
		Spec: corev1.ServiceSpec{
			Type:                  corev1.ServiceType(req.Type),
			Selector:              req.Selector,
			ExternalTrafficPolicy: corev1.ServiceExternalTrafficPolicyTypeLocal,
			SessionAffinity:       corev1.ServiceAffinityClientIP,
			Ports: []corev1.ServicePort{
				{
					Name:       "openvpn",
					Port:       int32(req.Port),
					TargetPort: intstr.FromInt(int(server.ServicePort)),
					Protocol:   corev1.Protocol(strings.ToUpper(server.Protocol)),
				},
				{
					Name:       "management",
					Port:       7505,
					TargetPort: intstr.FromInt(7505),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
	
	// 如果指定了 NodePort
	if req.NodePort > 0 {
		svc.Spec.Ports[0].NodePort = int32(req.NodePort)
	}
	
	createdSvc, err := s.k8sClient.CoreV1().Services(server.Namespace).Create(ctx, svc, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	
	// 根据 Service 类型更新 PublicAddr
	if req.Type == "LoadBalancer" {
		// LoadBalancer 类型：启动后台任务等待外部 IP
		go s.watchAndUpdatePublicAddr(&server, createdSvc.Name)
	} else if req.Type == "NodePort" {
		// NodePort 类型：立即更新为 原地址:NodePort
		nodePort := createdSvc.Spec.Ports[0].NodePort
		if server.PublicAddr != "" && nodePort > 0 {
			// 提取原地址（去掉端口）
			addr := server.PublicAddr
			if idx := strings.LastIndex(addr, ":"); idx > 0 {
				addr = addr[:idx]
			}
			// 更新为 地址:NodePort
			server.PublicAddr = fmt.Sprintf("%s:%d", addr, nodePort)
			s.db.Save(&server)
		}
	}
	
	return nil
}

// ListServices 列出服务的 Service
func (s *K8sServerService) ListServices(k8sServerID uint) ([]ServiceInfo, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, k8sServerID).Error; err != nil {
		return nil, err
	}
	
	ctx := context.Background()
	services, err := s.k8sClient.CoreV1().Services(server.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	
	var result []ServiceInfo
	for _, svc := range services.Items {
		info := ServiceInfo{
			Name:      svc.Name,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Selector:  svc.Spec.Selector,
		}
		
		if len(svc.Status.LoadBalancer.Ingress) > 0 {
			if svc.Status.LoadBalancer.Ingress[0].IP != "" {
				info.ExternalIP = svc.Status.LoadBalancer.Ingress[0].IP
			} else if svc.Status.LoadBalancer.Ingress[0].Hostname != "" {
				info.ExternalIP = svc.Status.LoadBalancer.Ingress[0].Hostname
			}
		}
		
		if len(svc.Spec.Ports) > 0 {
			info.Port = int(svc.Spec.Ports[0].Port)
			if svc.Spec.Ports[0].NodePort > 0 {
				info.NodePort = int(svc.Spec.Ports[0].NodePort)
			}
		}
		
		result = append(result, info)
	}
	
	return result, nil
}

// DeleteService 删除 Service
func (s *K8sServerService) DeleteService(k8sServerID uint, serviceName string) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, k8sServerID).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	return s.k8sClient.CoreV1().Services(server.Namespace).Delete(ctx, serviceName, metav1.DeleteOptions{})
}

// UpdateCRLInConfigMap 更新 ConfigMap 中的 CRL
func (s *K8sServerService) UpdateCRLInConfigMap(server *model.K8sServerInstance) error {
	ctx := context.Background()
	cmName := fmt.Sprintf("openvpn-%s-certs", server.Name)
	
	cm, err := s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		return err
	}
	
	// 更新 CRL
	cm.Data["crl.pem"] = server.CRL
	
	_, err = s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Update(ctx, cm, metav1.UpdateOptions{})
	return err
}

// watchAndUpdatePublicAddr 监听 LoadBalancer Service 并更新 PublicAddr
func (s *K8sServerService) watchAndUpdatePublicAddr(server *model.K8sServerInstance, serviceName string) {
	ctx := context.Background()
	
	// 最多等待 5 分钟
	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)
		
		svc, err := s.k8sClient.CoreV1().Services(server.Namespace).Get(ctx, serviceName, metav1.GetOptions{})
		if err != nil {
			continue
		}
		
		// 检查是否有外部 IP
		if len(svc.Status.LoadBalancer.Ingress) > 0 {
			var externalAddr string
			if svc.Status.LoadBalancer.Ingress[0].IP != "" {
				externalAddr = svc.Status.LoadBalancer.Ingress[0].IP
			} else if svc.Status.LoadBalancer.Ingress[0].Hostname != "" {
				externalAddr = svc.Status.LoadBalancer.Ingress[0].Hostname
			}
			
			if externalAddr != "" {
				// 获取 Service 端口
				var servicePort int32
				if len(svc.Spec.Ports) > 0 {
					servicePort = svc.Spec.Ports[0].Port
				}
				
				// 更新 PublicAddr 为 地址:端口
				if servicePort > 0 {
					server.PublicAddr = fmt.Sprintf("%s:%d", externalAddr, servicePort)
				} else {
					server.PublicAddr = externalAddr
				}
				s.db.Save(server)
				return
			}
		}
	}
}

type CreateServiceRequest struct {
	Name        string            `json:"name" binding:"required"`
	Type        string            `json:"type" binding:"required"` // LoadBalancer/NodePort
	Port        int               `json:"port" binding:"required"`
	NodePort    int               `json:"node_port"`               // 可选，NodePort 端口
	Selector    map[string]string `json:"selector" binding:"required"`
	Annotations string            `json:"annotations"` // JSON string
}

type ServiceInfo struct {
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	ClusterIP  string            `json:"cluster_ip"`
	ExternalIP string            `json:"external_ip"`
	Port       int               `json:"port"`
	NodePort   int               `json:"node_port"`
	Selector   map[string]string `json:"selector"`
}

func mustMarshal(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

type InitK8sServerRequest struct {
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	PublicAddr      string            `json:"public_addr"`      // 公网地址（客户端连接用）
	Network         string            `json:"network"`          // VPN 子网
	Netmask         string            `json:"netmask"`          // 子网掩码
	Protocol        string            `json:"protocol"`
	ServicePort     int               `json:"service_port"`
	Replicas        int               `json:"replicas"`
	DNS             []string          `json:"dns"`
	Routes          []string          `json:"routes"`
	Cipher          string            `json:"cipher"`
	Auth            string            `json:"auth"`
	Compression     string            `json:"compression"`
	MaxClients      int               `json:"max_clients"`
	TLSVersionMin   string            `json:"tls_version_min"`
	RedirectGateway bool              `json:"redirect_gateway"`
	ClientToClient  bool              `json:"client_to_client"`
	DuplicateCN     bool              `json:"duplicate_cn"`
	Resources       string            `json:"resources"`        // JSON 格式资源配置
	ServiceType     string            `json:"service_type"`
	ServiceAnnotations map[string]string `json:"service_annotations"`
	ServiceLabels   map[string]string `json:"service_labels"`
	CAExpireDays    int               `json:"ca_expire_days"`
}

// GetOnlineClients 获取K8s服务器的在线客户端
func (s *K8sServerService) GetOnlineClients(serverID uint) ([]map[string]interface{}, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return nil, err
	}

	log.Printf("[GetOnlineClients] Server: %s, Namespace: %s, MgmtPort: %d", server.Name, server.Namespace, server.MgmtPort)

	// 获取所有Pod
	ctx := context.Background()
	labelSelector := fmt.Sprintf("app=openvpn,instance=%s", server.Name)
	pods, err := s.k8sClient.CoreV1().Pods(server.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return nil, fmt.Errorf("list pods: %w", err)
	}

	log.Printf("[GetOnlineClients] Found %d pods with selector: %s", len(pods.Items), labelSelector)

	if len(pods.Items) == 0 {
		return []map[string]interface{}{}, nil
	}

	// 从每个Pod获取在线客户端
	var allClients []map[string]interface{}
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, pod := range pods.Items {
		if pod.Status.Phase != corev1.PodRunning {
			log.Printf("[GetOnlineClients] Skipping pod %s: phase=%s", pod.Name, pod.Status.Phase)
			continue
		}

		wg.Add(1)
		go func(podName, podIP string) {
			defer wg.Done()

			if podIP == "" {
				log.Printf("[GetOnlineClients] Pod %s has no IP", podName)
				return
			}

			log.Printf("[GetOnlineClients] Connecting to pod %s (%s:%d)", podName, podIP, server.MgmtPort)

			// 连接到Pod的management接口
			client := openvpn.NewManagementClient(podIP, server.MgmtPort)
			if err := client.Connect(); err != nil {
				log.Printf("[GetOnlineClients] Failed to connect to %s:%d: %v", podIP, server.MgmtPort, err)
				return
			}
			defer client.Close()

			// 获取状态
			status, err := client.GetStatus()
			if err != nil {
				log.Printf("[GetOnlineClients] Failed to get status from %s: %v", podIP, err)
				return
			}

			log.Printf("[GetOnlineClients] Got status from %s: %s", podIP, status[:min(100, len(status))])

			// 解析状态
			clients := openvpn.ParseStatusOutput(status)
			
			log.Printf("[GetOnlineClients] Parsed %d clients from pod %s", len(clients), podName)
			
			// 添加Pod信息
			for i := range clients {
				clients[i]["pod_name"] = podName
				clients[i]["pod_ip"] = podIP
			}

			mu.Lock()
			allClients = append(allClients, clients...)
			mu.Unlock()
		}(pod.Name, pod.Status.PodIP)
	}

	wg.Wait()
	log.Printf("[GetOnlineClients] Total clients: %d", len(allClients))
	return allClients, nil
}

// KickClient 强制断开K8s服务器的客户端
func (s *K8sServerService) KickClient(serverID uint, username string) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return err
	}

	// 获取所有Pod
	ctx := context.Background()
	labelSelector := fmt.Sprintf("app=openvpn,instance=%s", server.Name)
	pods, err := s.k8sClient.CoreV1().Pods(server.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return fmt.Errorf("list pods: %w", err)
	}

	// 尝试从每个Pod断开客户端
	var lastErr error
	for _, pod := range pods.Items {
		if pod.Status.Phase != corev1.PodRunning {
			continue
		}

		client := openvpn.NewManagementClient(pod.Status.PodIP, server.MgmtPort)
		if err := client.Connect(); err != nil {
			lastErr = err
			continue
		}

		err := client.KillClient(username)
		client.Close()
		
		if err == nil {
			return nil // 成功断开
		}
		lastErr = err
	}

	if lastErr != nil {
		return fmt.Errorf("failed to kick client: %w", lastErr)
	}
	return fmt.Errorf("client not found")
}

// GetServerConfig 获取服务端配置文件内容
func (s *K8sServerService) GetServerConfig(serverID uint) (string, error) {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return "", err
	}
	
	ctx := context.Background()
	cm, err := s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Get(ctx, fmt.Sprintf("openvpn-%s-certs", server.Name), metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("get configmap: %w", err)
	}
	
	return cm.Data["server.conf"], nil
}

// UpdateServerConfig 更新服务端配置文件
func (s *K8sServerService) UpdateServerConfig(serverID uint, rawConfig string) error {
	var server model.K8sServerInstance
	if err := s.db.First(&server, serverID).Error; err != nil {
		return err
	}
	
	ctx := context.Background()
	cm, err := s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Get(ctx, fmt.Sprintf("openvpn-%s-certs", server.Name), metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("get configmap: %w", err)
	}
	
	cm.Data["server.conf"] = rawConfig
	
	if _, err := s.k8sClient.CoreV1().ConfigMaps(server.Namespace).Update(ctx, cm, metav1.UpdateOptions{}); err != nil {
		return fmt.Errorf("update configmap: %w", err)
	}
	
	// 触发 Pod 重启以应用新配置
	return s.triggerRollout(server.Namespace, fmt.Sprintf("openvpn-%s", server.Name))
}
