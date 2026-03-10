package model

import (
	"time"
)

// ServerInstance OpenVPN 服务端实例
type ServerInstance struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"uniqueIndex;not null" json:"name"`
	PublicAddr      string    `json:"public_addr"` // 公网地址（客户端连接用）
	ConfigPath      string    `json:"config_path"`
	MgmtHost        string    `json:"mgmt_host"`
	MgmtPort        int       `json:"mgmt_port"`
	Protocol        string    `json:"protocol"`
	Port            int       `json:"port"`
	Network         string    `json:"network"`
	Netmask         string    `json:"netmask"`
	Status          string    `json:"status"`      // running/stopped/error
	InitStatus      string    `json:"init_status"` // pending/running/done/error
	InitLog         string    `json:"init_log" gorm:"type:text"`
	Version         string    `json:"version"` // OpenVPN version
	CAExpireDays    int       `json:"ca_expire_days" gorm:"default:3650"` // CA 证书有效期(天)
	CAExpiry        time.Time `json:"ca_expiry"`   // CA 证书过期时间
	DNS             string    `json:"dns" gorm:"type:text"`             // JSON array
	Routes          string    `json:"routes" gorm:"type:text"`          // JSON array
	Cipher          string    `json:"cipher"`
	Auth            string    `json:"auth"`
	Compression     string    `json:"compression"`
	MaxClients      int       `json:"max_clients"`
	TLSVersionMin   string    `json:"tls_version_min"`
	RedirectGateway bool      `json:"redirect_gateway"`
	ClientToClient  bool      `json:"client_to_client"`
	DuplicateCN     bool      `json:"duplicate_cn"`
	IPv6Network     string    `json:"ipv6_network"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// K8sServerInstance K8s 环境的 OpenVPN 服务实例
type K8sServerInstance struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"uniqueIndex;not null" json:"name"`
	Namespace       string    `gorm:"uniqueIndex;not null" json:"namespace"` // K8s namespace
	PublicAddr      string    `json:"public_addr"`  // 公网地址（客户端连接用）
	Network         string    `json:"network"`    // 分配的子网 (26位掩码)
	Netmask         string    `json:"netmask"`
	MgmtPort        int       `json:"mgmt_port"`  // 分配的管理端口
	ServicePort     int       `json:"service_port"` // 服务端口 (从31194开始)
	Protocol        string    `json:"protocol"`
	Replicas        int       `json:"replicas" gorm:"default:1"`
	Status          string    `json:"status"`      // running/stopped/error
	InitStatus      string    `json:"init_status"` // pending/running/done/error
	InitLog         string    `json:"init_log" gorm:"type:text"`
	
	// PKI 数据存储在数据库
	CACert          string    `json:"-" gorm:"type:text"` // CA 证书
	CAKey           string    `json:"-" gorm:"type:text"` // CA 私钥
	ServerCert      string    `json:"-" gorm:"type:text"` // 服务端证书
	ServerKey       string    `json:"-" gorm:"type:text"` // 服务端私钥
	DHParams        string    `json:"-" gorm:"type:text"` // DH 参数
	TLSAuthKey      string    `json:"-" gorm:"type:text"` // TLS-Auth 密钥
	CRL             string    `json:"-" gorm:"type:text"` // 证书吊销列表
	
	CAExpireDays    int       `json:"ca_expire_days" gorm:"default:3650"`
	CAExpiry        time.Time `json:"ca_expiry"`
	DNS             string    `json:"dns" gorm:"type:text"`
	Routes          string    `json:"routes" gorm:"type:text"`
	Cipher          string    `json:"cipher"`
	Auth            string    `json:"auth"`
	Compression     string    `json:"compression"`
	MaxClients      int       `json:"max_clients"`
	TLSVersionMin   string    `json:"tls_version_min"`
	RedirectGateway bool      `json:"redirect_gateway"`
	ClientToClient  bool      `json:"client_to_client"`
	DuplicateCN     bool      `json:"duplicate_cn"`
	
	// 资源配置
	Resources       string    `json:"resources" gorm:"type:text"` // JSON: {"requests":{"cpu":"1","memory":"1Gi"},"limits":{"cpu":"1","memory":"1Gi"}}
	
	// Service 配置
	ServiceType     string    `json:"service_type"` // LoadBalancer/NodePort
	ServiceAnnotations string `json:"service_annotations" gorm:"type:text"` // JSON
	ServiceLabels   string    `json:"service_labels" gorm:"type:text"` // JSON
	
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SubnetAllocation 子网分配记录
type SubnetAllocation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Network   string    `gorm:"uniqueIndex;not null" json:"network"` // 10.8.x.0/26
	ServerID  uint      `json:"server_id"`
	Allocated bool      `json:"allocated"`
	CreatedAt time.Time `json:"created_at"`
}

// PortAllocation 端口分配记录
type PortAllocation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Port      int       `gorm:"uniqueIndex;not null" json:"port"`
	PortType  string    `json:"port_type"` // mgmt/service
	ServerID  uint      `json:"server_id"`
	Allocated bool      `json:"allocated"`
	CreatedAt time.Time `json:"created_at"`
}

// Client VPN 客户端
type Client struct {
	ID              uint              `gorm:"primaryKey" json:"id"`
	ServerID        *uint             `gorm:"uniqueIndex:idx_server_username;constraint:OnDelete:CASCADE" json:"server_id"`
	Server          *ServerInstance   `gorm:"foreignKey:ServerID" json:"-"`
	K8sServerID     *uint             `gorm:"index;constraint:OnDelete:CASCADE" json:"k8s_server_id"` // K8s 服务实例 ID
	K8sServer       *K8sServerInstance `gorm:"foreignKey:K8sServerID" json:"-"`
	CommonName      string            `json:"common_name"` // 证书名称(可共享)
	Username        string            `gorm:"uniqueIndex:idx_server_username" json:"username"` // 登录用户名(唯一)
	Email           string            `json:"email"`
	Password        string            `json:"-"` // 密码哈希，不返回给前端
	StaticIP        string            `json:"static_ip"`
	StaticIPv6      string            `json:"static_ipv6"`
	Routes          string            `json:"routes"` // JSON array
	Enabled         bool      `json:"enabled"`
	MFAEnabled      bool      `json:"mfa_enabled"`
	MFASecret       string    `json:"mfa_secret"`
	CertExpireDays  int       `json:"cert_expire_days" gorm:"default:825"` // 证书有效期(天)
	CertSerial      string    `json:"cert_serial"`
	CertExpiry      time.Time `json:"cert_expiry"`
	Revoked         bool      `json:"revoked"`
	RevokedAt       *time.Time `json:"revoked_at"`
	
	// K8s 服务专用：证书和配置存储在数据库
	ClientCert      string    `json:"-" gorm:"type:text"` // 客户端证书
	ClientKey       string    `json:"-" gorm:"type:text"` // 客户端私钥
	CCDConfig       string    `json:"-" gorm:"type:text"` // CCD 配置内容
	
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ConnectionLog 连接日志
type ConnectionLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ServerID      uint      `gorm:"index" json:"server_id"`
	ClientID      uint      `gorm:"index" json:"client_id"`
	CommonName    string    `json:"common_name"`
	RealAddress   string    `json:"real_address"`
	VirtualAddr   string    `json:"virtual_addr"`
	BytesReceived uint64    `json:"bytes_received"`
	BytesSent     uint64    `json:"bytes_sent"`
	ConnectedAt   time.Time `json:"connected_at"`
	DisconnectedAt *time.Time `json:"disconnected_at"`
}

// AuditLog 操作审计日志
type AuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	Details   string    `json:"details"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

// User 管理员用户
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Password  string    `json:"-"`
	Email     string    `json:"email"`
	Role      string    `json:"role"` // admin/operator/viewer
	MFAEnabled bool     `json:"mfa_enabled"`
	MFASecret string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServerConfig 服务端配置模板
type ServerConfig struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex" json:"name"`
	Protocol    string    `json:"protocol"`
	Port        int       `json:"port"`
	Network     string    `json:"network"`
	Netmask     string    `json:"netmask"`
	DNS         []string  `gorm:"serializer:json" json:"dns"`
	Routes      []string  `gorm:"serializer:json" json:"routes"`
	Cipher      string    `json:"cipher"`
	Auth        string    `json:"auth"`
	Compression string    `json:"compression"`
	ExtraConfig string    `json:"extra_config" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
}

// EmailConfig 邮件服务器配置
type EmailConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SMTPHost  string    `json:"smtp_host"`
	SMTPPort  int       `json:"smtp_port"`
	Username  string    `json:"username"`
	Password  string    `json:"-"` // 不返回给前端
	FromEmail string    `json:"from_email"`
	FromName  string    `json:"from_name"`
	UseTLS    bool      `json:"use_tls"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
