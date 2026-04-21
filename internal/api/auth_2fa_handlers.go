package api

import (
	"net/http"

	"github.com/cyapow/email-gateway/internal/auth"
	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
)

func handleSetupTOTP(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := storage.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "EmailGateway",
		AccountName: user.Email,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate TOTP key"})
		return
	}

	// Store secret temporarily
	user.TOTPSecret = key.Secret()
	storage.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"secret": key.Secret(),
		"url":    key.URL(),
	})
}

type VerifyTOTPRequest struct {
	Code string `json:"code" binding:"required"`
}

func handleVerifyTOTPSetup(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := storage.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var req VerifyTOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	valid := totp.Validate(req.Code, user.TOTPSecret)
	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid TOTP code"})
		return
	}

	// Mark as setup and enabled
	user.IsTOTPEnabled = true
	user.Is2FASetup = true
	storage.DB.Save(&user)

	// Issue a FULL token
	token, err := auth.GenerateToken(user.ID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}

func handleVerify2FA(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := storage.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var req VerifyTOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	valid := totp.Validate(req.Code, user.TOTPSecret)
	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid TOTP code"})
		return
	}

	// Issue a FULL token
	token, err := auth.GenerateToken(user.ID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
