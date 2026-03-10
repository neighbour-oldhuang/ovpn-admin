package main

import (
	"fmt"
	"log"
	"net/http"

	"ovpn-admin/internal/api"
	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/config"
	"ovpn-admin/internal/model"
	"ovpn-admin/internal/openvpn"
	"ovpn-admin/internal/repository"
	"ovpn-admin/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	var db *gorm.DB
	var err error
	if cfg.Database.Type == "postgres" {
		db, err = gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	} else {
		db, err = gorm.Open(sqlite.Open(cfg.Database.DSN), &gorm.Config{})
	}
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// 自动迁移
	db.AutoMigrate(
		&model.ServerInstance{}, 
		&model.K8sServerInstance{},
		&model.SubnetAllocation{},
		&model.PortAllocation{},
		&model.Client{}, 
		&model.User{}, 
		&model.AuditLog{}, 
		&model.ConnectionLog{}, 
		&model.ServerConfig{},
		&model.EmailConfig{},
	)

	// 初始化仓储
	serverRepo := repository.NewServerRepository(db)
	clientRepo := repository.NewClientRepository(db)
	userRepo := repository.NewUserRepository(db)
	_ = repository.NewAuditLogRepository(db) // 预留审计日志功能

	// 初始化服务
	pkiManager := openvpn.NewPKIManager(cfg.OpenVPN.EasyRSADir, cfg.OpenVPN.ConfigDir)
	configGen := openvpn.NewConfigGenerator(cfg.OpenVPN.ConfigDir)
	
	serverService := service.NewServerService(serverRepo, pkiManager, configGen)
	clientService := service.NewClientService(clientRepo, serverRepo, pkiManager, configGen)
	
	// K8s 服务 (可选，如果配置了 kubeconfig)
	var k8sServerService *service.K8sServerService
	var k8sServerHandler *api.K8sServerHandler
	if cfg.K8s.Enabled {
		k8sServerService, err = service.NewK8sServerService(db, pkiManager, cfg.K8s.Kubeconfig)
		if err != nil {
			log.Printf("Warning: K8s service init failed: %v", err)
		} else {
			k8sServerHandler = api.NewK8sServerHandler(k8sServerService)
		}
	}

	// 初始化处理器
	serverHandler := api.NewServerHandler(serverService)
	clientHandler := api.NewClientHandler(clientService)
	authHandler := api.NewAuthHandler(userRepo, cfg.Security.JWTSecret)
	settingsHandler := api.NewSettingsHandler(db)

	// 设置路由
	r := gin.Default()
	r.Use(corsMiddleware())

	// 公开路由
	r.POST("/api/auth/login", authHandler.Login)

	// 需要认证的路由
	authorized := r.Group("/api")
	authorized.Use(authMiddleware(cfg.Security.JWTSecret))
	{
		// 服务端管理
		authorized.POST("/servers", serverHandler.InitServer)
		authorized.GET("/servers", serverHandler.ListServers)
		authorized.GET("/servers/:id", serverHandler.GetServer)
		authorized.POST("/servers/:id/start", serverHandler.StartServer)
		authorized.POST("/servers/:id/stop", serverHandler.StopServer)
		authorized.GET("/servers/:id/config", serverHandler.GetServerConfig)
		authorized.PUT("/servers/:id/config", serverHandler.UpdateServerConfig)
		authorized.DELETE("/servers/:id", serverHandler.DeleteServer)
		authorized.GET("/servers/:id/online-clients", serverHandler.GetOnlineClients)
		authorized.POST("/servers/:id/kick/:username", serverHandler.KickClient)

		// 客户端管理
		authorized.POST("/clients", clientHandler.CreateClient)
		authorized.GET("/clients", clientHandler.ListClients)
		authorized.GET("/clients/:id/config", clientHandler.DownloadClientConfig)
		authorized.GET("/clients/:id/mfa-qr", clientHandler.GetClientMFAQR)
		authorized.POST("/clients/:id/mfa-reset", clientHandler.ResetClientMFA)
		authorized.POST("/clients/:id/password-reset", clientHandler.ResetClientPassword)
		authorized.POST("/clients/:id/revoke", clientHandler.RevokeClient)
		authorized.POST("/clients/:id/renew", clientHandler.RenewClient)

		// 设置
		authorized.GET("/settings/email", settingsHandler.GetEmailConfig)
		authorized.POST("/settings/email", settingsHandler.SaveEmailConfig)
		authorized.POST("/settings/email/test", settingsHandler.TestEmail)

		// MFA
		authorized.POST("/auth/mfa/enable", authHandler.EnableMFA)
		authorized.POST("/auth/mfa/confirm", authHandler.ConfirmMFA)
		
		// K8s 服务端管理
		if k8sServerHandler != nil {
			authorized.POST("/k8s-servers", k8sServerHandler.InitServer)
			authorized.GET("/k8s-servers", k8sServerHandler.ListServers)
			authorized.GET("/k8s-servers/:id", k8sServerHandler.GetServer)
			authorized.DELETE("/k8s-servers/:id", k8sServerHandler.DeleteServer)
			authorized.GET("/k8s-servers/:id/status", k8sServerHandler.GetServerStatus)
			authorized.POST("/k8s-servers/:id/scale", k8sServerHandler.ScaleServer)
			authorized.POST("/k8s-servers/:id/start", k8sServerHandler.StartServer)
			authorized.GET("/k8s-servers/:id/config", k8sServerHandler.GetServerConfig)
			authorized.PUT("/k8s-servers/:id/config", k8sServerHandler.UpdateServerConfig)
			
			// K8s 客户端管理
			authorized.POST("/k8s-servers/:id/clients", k8sServerHandler.CreateClient)
			authorized.GET("/k8s-servers/:id/clients", k8sServerHandler.ListClients)
			authorized.GET("/k8s-servers/:id/online-clients", k8sServerHandler.GetOnlineClients)
			authorized.POST("/k8s-servers/:id/kick/:username", k8sServerHandler.KickClient)
			authorized.GET("/k8s-servers/clients/:clientId/config", k8sServerHandler.GetClientConfig)
			authorized.POST("/k8s-servers/clients/:clientId/revoke", k8sServerHandler.RevokeClient)
			authorized.DELETE("/k8s-servers/clients/:clientId", k8sServerHandler.DeleteClient)
			
			// K8s Service 管理
			authorized.POST("/k8s-servers/:id/services", k8sServerHandler.CreateService)
			authorized.GET("/k8s-servers/:id/services", k8sServerHandler.ListServices)
			authorized.DELETE("/k8s-servers/:id/services/:serviceName", k8sServerHandler.DeleteService)
			
			// Pod 初始化 API (无需认证，供 Pod 内部调用)
			r.POST("/api/k8s-servers/:id/allocate-subnet", k8sServerHandler.AllocateSubnet)
			r.POST("/api/k8s-servers/:id/allocate-mgmt-port", k8sServerHandler.AllocateMgmtPort)
			r.GET("/api/k8s-servers/:id/certs", k8sServerHandler.GetCerts)
		}
	}

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("failed to start server:", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func authMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := auth.ValidateJWT(token, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
