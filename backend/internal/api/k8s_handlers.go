package api

import (
	"log"
	"net/http"
	"strconv"

	"ovpn-admin/internal/service"

	"github.com/gin-gonic/gin"
)

type K8sServerHandler struct {
	service *service.K8sServerService
}

func NewK8sServerHandler(svc *service.K8sServerService) *K8sServerHandler {
	return &K8sServerHandler{service: svc}
}

func (h *K8sServerHandler) InitServer(c *gin.Context) {
	var req service.InitK8sServerRequest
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

func (h *K8sServerHandler) ListServers(c *gin.Context) {
	servers, err := h.service.ListServers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, servers)
}

func (h *K8sServerHandler) GetServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	server, err := h.service.GetServer(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return
	}

	c.JSON(http.StatusOK, server)
}

func (h *K8sServerHandler) DeleteServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	if err := h.service.DeleteServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *K8sServerHandler) GetServerStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	status, err := h.service.GetServerStatus(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

func (h *K8sServerHandler) ScaleServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	var req struct {
		Replicas int `json:"replicas"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ScaleServer(uint(id), req.Replicas); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "scaled"})
}

func (h *K8sServerHandler) StartServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	if err := h.service.StartServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "started"})
}

// AllocateSubnet Pod 启动时申请子网
func (h *K8sServerHandler) AllocateSubnet(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	network, netmask, err := h.service.AllocateSubnetForServer(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"network": network,
		"netmask": netmask,
	})
}

// AllocateMgmtPort Pod 启动时申请管理端口
func (h *K8sServerHandler) AllocateMgmtPort(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	port, err := h.service.AllocateMgmtPortForServer(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"port": port})
}

// GetCerts Pod 启动时获取证书
func (h *K8sServerHandler) GetCerts(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	certs, err := h.service.GetServerCerts(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, certs)
}


// K8s 客户端管理 handlers
func (h *K8sServerHandler) CreateClient(c *gin.Context) {
	var req service.CreateK8sClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := h.service.CreateClient(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, client)
}

func (h *K8sServerHandler) ListClients(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	clients, err := h.service.ListClients(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clients)
}

func (h *K8sServerHandler) GetClientConfig(c *gin.Context) {
	clientID, _ := strconv.ParseUint(c.Param("clientId"), 10, 32)
	
	config, err := h.service.GenerateClientConfig(uint(clientID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "application/x-openvpn-profile")
	c.Header("Content-Disposition", "attachment; filename=client.ovpn")
	c.String(http.StatusOK, config)
}

func (h *K8sServerHandler) RevokeClient(c *gin.Context) {
	clientID, _ := strconv.ParseUint(c.Param("clientId"), 10, 32)
	
	if err := h.service.RevokeClient(uint(clientID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "revoked, restart required"})
}

func (h *K8sServerHandler) DeleteClient(c *gin.Context) {
	clientID, _ := strconv.ParseUint(c.Param("clientId"), 10, 32)
	
	if err := h.service.DeleteClient(uint(clientID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// Service 管理
func (h *K8sServerHandler) CreateService(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	var req service.CreateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.service.CreateService(uint(id), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "created"})
}

func (h *K8sServerHandler) ListServices(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	services, err := h.service.ListServices(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, services)
}

func (h *K8sServerHandler) DeleteService(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	serviceName := c.Param("serviceName")
	
	if err := h.service.DeleteService(uint(id), serviceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// GetOnlineClients 获取在线客户端
func (h *K8sServerHandler) GetOnlineClients(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	clients, err := h.service.GetOnlineClients(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	log.Printf("[API] Returning %d clients: %+v", len(clients), clients)
	c.JSON(http.StatusOK, gin.H{"data": clients})
}

// KickClient 强制断开客户端
func (h *K8sServerHandler) KickClient(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	username := c.Param("username")
	
	if err := h.service.KickClient(uint(id), username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "kicked"})
}

// GetServerConfig 获取服务端配置文件内容
func (h *K8sServerHandler) GetServerConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	config, err := h.service.GetServerConfig(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": config})
}

// UpdateServerConfig 更新服务端配置文件
func (h *K8sServerHandler) UpdateServerConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req struct {
		RawConfig string `json:"raw_config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.UpdateServerConfig(uint(id), req.RawConfig); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
