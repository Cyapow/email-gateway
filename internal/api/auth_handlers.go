package api

import (
	"net/http"

	"github.com/cyapow/email-gateway/internal/auth"
	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func handleLogin(c *gin.Context) {
	// Check if Email Auth is enabled
	var emailEnabled models.SystemConfig
	if err := storage.DB.Where("key = ?", "AUTH_EMAIL_ENABLED").First(&emailEnabled).Error; err != nil || emailEnabled.Value != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Email authentication is disabled"})
		return
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := storage.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Successful 1FA
	requires2FA := true
	// If setup but TOTP is disabled, and no passkeys (we'll add passkeys later), then maybe 2FA not required?
	// But the requirement says "mandatory 2FA setup on the first login".
	if user.Is2FASetup && !user.IsTOTPEnabled {
		requires2FA = false
	}

	token, err := auth.GenerateToken(user.ID, requires2FA)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":        token,
		"requires_2fa": requires2FA,
		"setup_needed": !user.Is2FASetup,
	})
}

func handleMe(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := storage.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":             user.ID,
		"email":          user.Email,
		"is_2fa_enabled": user.IsTOTPEnabled,
		"is_2fa_setup":   user.Is2FASetup,
	})
}

func handleGetAuthConfig(c *gin.Context) {
	var configs []models.SystemConfig
	storage.DB.Where("key LIKE ?", "AUTH_%_ENABLED").Find(&configs)

	authMethods := make(map[string]bool)
	for _, cfg := range configs {
		authMethods[cfg.Key] = cfg.Value == "true"
	}

	c.JSON(http.StatusOK, authMethods)
}
