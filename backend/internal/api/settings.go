package api

import (
	"net/http"
	"ovpn-admin/internal/email"
	"ovpn-admin/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SettingsHandler struct {
	db *gorm.DB
}

func NewSettingsHandler(db *gorm.DB) *SettingsHandler {
	return &SettingsHandler{db: db}
}

// GetEmailConfig 获取邮件配置
func (h *SettingsHandler) GetEmailConfig(c *gin.Context) {
	var config model.EmailConfig
	if err := h.db.First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{"data": nil})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": config})
}

// SaveEmailConfig 保存邮件配置
func (h *SettingsHandler) SaveEmailConfig(c *gin.Context) {
	var req model.EmailConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	var config model.EmailConfig
	err := h.db.First(&config).Error
	
	if err == gorm.ErrRecordNotFound {
		// 创建新配置
		if err := h.db.Create(&req).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "配置已保存"})
		return
	}
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// 更新配置
	config.SMTPHost = req.SMTPHost
	config.SMTPPort = req.SMTPPort
	config.Username = req.Username
	if req.Password != "" {
		config.Password = req.Password
	}
	config.FromEmail = req.FromEmail
	config.FromName = req.FromName
	config.UseTLS = req.UseTLS
	
	if err := h.db.Save(&config).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "配置已更新"})
}

// TestEmail 测试邮件发送
func (h *SettingsHandler) TestEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	var config model.EmailConfig
	if err := h.db.First(&config).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先配置邮件服务器"})
		return
	}
	
	emailService := email.NewEmailService(
		config.SMTPHost,
		config.SMTPPort,
		config.Username,
		config.Password,
		config.FromEmail,
		config.FromName,
		config.UseTLS,
	)
	
	err := emailService.SendMail(req.Email, "测试邮件", "<p>这是一封测试邮件，如果您收到此邮件，说明邮件配置正确。</p>")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送失败: " + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "测试邮件已发送"})
}
