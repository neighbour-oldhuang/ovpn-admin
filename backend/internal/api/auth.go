package api

import (
	"net/http"
	"time"

	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/repository"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userRepo  *repository.UserRepository
	jwtSecret string
}

func NewAuthHandler(userRepo *repository.UserRepository, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	MFACode  string `json:"mfa_code"`
}

// Login 登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userRepo.GetByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !auth.CheckPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// 验证 MFA
	if user.MFAEnabled {
		if req.MFACode == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "mfa_required"})
			return
		}
		if !auth.ValidateMFACode(user.MFASecret, req.MFACode) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid mfa code"})
			return
		}
	}

	token, err := auth.GenerateJWT(user.ID, user.Username, user.Role, h.jwtSecret, 24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

// EnableMFA 启用 MFA
func (h *AuthHandler) EnableMFA(c *gin.Context) {
	user, err := h.userRepo.GetByUsername(c.GetString("username"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	secret, err := auth.GenerateMFASecret()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	qrURL := auth.GenerateTOTPURL("OpenVPN Admin", user.Username, secret)

	c.JSON(http.StatusOK, gin.H{
		"secret": secret,
		"qr_url": qrURL,
	})
}

// ConfirmMFA 确认 MFA
func (h *AuthHandler) ConfirmMFA(c *gin.Context) {
	var req struct {
		Secret string `json:"secret" binding:"required"`
		Code   string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !auth.ValidateMFACode(req.Secret, req.Code) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid code"})
		return
	}

	user, _ := h.userRepo.GetByUsername(c.GetString("username"))
	user.MFAEnabled = true
	user.MFASecret = req.Secret

	if err := h.userRepo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "mfa enabled"})
}
