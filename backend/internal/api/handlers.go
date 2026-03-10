package api

import (
	"net/http"
	"ovpn-admin/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ServerHandler struct {
	service *service.ServerService
}

func NewServerHandler(service *service.ServerService) *ServerHandler {
	return &ServerHandler{service: service}
}

// InitServer 初始化服务端实例
func (h *ServerHandler) InitServer(c *gin.Context) {
	var req service.InitServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	instance, err := h.service.InitializeServer(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, instance)
}

// ListServers 列出所有服务端实例
func (h *ServerHandler) ListServers(c *gin.Context) {
	servers, err := h.service.ListServers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, servers)
}

// GetServer 获取单个实例（含初始化进度）
func (h *ServerHandler) GetServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	server, err := h.service.Repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, server)
}

// StartServer 启动服务
func (h *ServerHandler) StartServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.StartServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "started"})
}

// StopServer 停止服务
func (h *ServerHandler) StopServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.StopServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "stopped"})
}

// UpdateServerConfig 更新服务端配置
func (h *ServerHandler) UpdateServerConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req service.UpdateServerConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.UpdateServerConfig(uint(id), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

// GetServerConfig 获取服务端配置文件内容
func (h *ServerHandler) GetServerConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	config, err := h.service.GetServerConfig(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": config})
}

type ClientHandler struct {
	service *service.ClientService
}

func NewClientHandler(service *service.ClientService) *ClientHandler {
	return &ClientHandler{service: service}
}

// CreateClient 创建客户端
func (h *ClientHandler) CreateClient(c *gin.Context) {
	var req service.CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, password, err := h.service.CreateClient(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"client": client,
		"password": password,
	})
}

// DownloadClientConfig 下载客户端配置
func (h *ClientHandler) DownloadClientConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	config, err := h.service.GenerateClientConfig(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	client, _ := h.service.Repo.GetByID(uint(id))
	filename := client.CommonName + ".ovpn"

	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "application/x-openvpn-profile", []byte(config))
}

// RevokeClient 吊销客户端
func (h *ClientHandler) RevokeClient(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.RevokeClient(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "revoked"})
}

// RenewClient 续期客户端
func (h *ClientHandler) RenewClient(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.RenewClient(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "renewed"})
}

// GetClientMFAQR 获取客户端 MFA 二维码
func (h *ClientHandler) GetClientMFAQR(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	qrCode, err := h.service.GetMFAQRCode(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Data(http.StatusOK, "image/png", qrCode)
}

// ResetClientMFA 重置客户端 MFA
func (h *ClientHandler) ResetClientMFA(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.ResetMFA(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "MFA reset"})
}

// ResetClientPassword 重置客户端密码
func (h *ClientHandler) ResetClientPassword(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	newPassword, err := h.service.ResetPassword(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"password": newPassword})
}

// DeleteServer 删除服务端实例
func (h *ServerHandler) DeleteServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.DeleteServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// GetOnlineClients 获取在线客户端
func (h *ServerHandler) GetOnlineClients(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	clients, err := h.service.GetOnlineClients(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": clients})
}

// KickClient 强制断开客户端
func (h *ServerHandler) KickClient(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	username := c.Param("username")
	if err := h.service.KickClient(uint(id), username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "kicked"})
}

// ListClients 列出客户端
func (h *ClientHandler) ListClients(c *gin.Context) {
	serverID, _ := strconv.ParseUint(c.Query("server_id"), 10, 32)
	clients, err := h.service.Repo.ListByServer(uint(serverID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, clients)
}
