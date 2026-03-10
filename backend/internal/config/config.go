package config

import (
	"log"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	OpenVPN  OpenVPNConfig  `mapstructure:"openvpn"`
	Security SecurityConfig `mapstructure:"security"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	K8s      K8sConfig      `mapstructure:"k8s"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type DatabaseConfig struct {
	Type string `mapstructure:"type"`
	DSN  string `mapstructure:"dsn"`
}

type OpenVPNConfig struct {
	ManagementPortStart int    `mapstructure:"management_port_start"`
	ConfigDir           string `mapstructure:"config_dir"`
	EasyRSADir          string `mapstructure:"easy_rsa_dir"`
}

type SecurityConfig struct {
	JWTSecret      string `mapstructure:"jwt_secret"`
	SessionTimeout string `mapstructure:"session_timeout"`
	MFAIssuer      string `mapstructure:"mfa_issuer"`
}

type LoggingConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

type K8sConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Kubeconfig string `mapstructure:"kubeconfig"`
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./backend")
	
	// 设置默认值
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("database.type", "sqlite")
	viper.SetDefault("database.dsn", "ovpn_admin.db")
	viper.SetDefault("openvpn.management_port_start", 7505)
	viper.SetDefault("openvpn.config_dir", "/etc/openvpn")
	viper.SetDefault("openvpn.easy_rsa_dir", "/usr/share/easy-rsa")
	viper.SetDefault("security.jwt_secret", "change-me-in-production")
	viper.SetDefault("security.session_timeout", "24h")
	viper.SetDefault("security.mfa_issuer", "OpenVPN Admin")
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.file", "ovpn-admin.log")
	viper.SetDefault("k8s.enabled", false)
	viper.SetDefault("k8s.kubeconfig", "")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: config file not found, using defaults: %v", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode config: %v", err)
	}

	// K8s 模式下强制使用 PostgreSQL
	if config.K8s.Enabled && config.Database.Type != "postgres" {
		log.Fatalf("K8s deployment requires PostgreSQL database, sqlite is not supported")
	}

	return &config
}
