package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mini-bank-platform/internal/models"
	"mini-bank-platform/internal/services"
)

type AuthHandler struct {
	authService  *services.AuthService
	auditService *services.AuditService
}

func NewAuthHandler(authService *services.AuthService, auditService *services.AuditService) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		auditService: auditService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: please check your input"})
		return
	}

	resp, err := h.authService.Register(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log successful registration
	h.auditService.LogAudit(
		&resp.User.ID,
		services.AuditRegister,
		"user",
		&resp.User.ID,
		map[string]interface{}{"email": resp.User.Email},
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	resp, err := h.authService.Login(req)
	if err != nil {
		// Log failed login attempt
		h.auditService.LogAudit(
			nil,
			services.AuditLoginFailed,
			"user",
			nil,
			map[string]interface{}{"email": req.Email, "reason": err.Error()},
			c.ClientIP(),
			c.Request.UserAgent(),
		)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Log successful login
	h.auditService.LogAudit(
		&resp.User.ID,
		services.AuditLogin,
		"user",
		&resp.User.ID,
		map[string]interface{}{"email": resp.User.Email},
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) GetMe(c *gin.Context) {
	userID := c.GetString("user_id")
	user, err := h.authService.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}
