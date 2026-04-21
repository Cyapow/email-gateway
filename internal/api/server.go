package api

import (
	"log"
	"net/http"
	"strconv"

	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/queue"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type SendEmailRequest struct {
	ServiceID uint   `json:"service_id"`
	Subject   string `json:"subject" binding:"required"`
	From      string `json:"from" binding:"required"`
	To        string `json:"to" binding:"required"`
	BodyHTML  string `json:"body_html"`
	BodyText  string `json:"body_text"`
}

func StartAPIServer(addr string) {
	r := gin.Default()

	// Enable CORS
	r.Use(cors.Default())

	v1 := r.Group("/v1")
	{
		v1.GET("/auth/config", handleGetAuthConfig)
		v1.POST("/auth/login", handleLogin)

		v1.GET("/auth/oauth/:provider", handleOAuthLogin)
		v1.GET("/auth/oauth/:provider/callback", handleOAuthCallback)

		protected := v1.Group("")
		protected.Use(AuthMiddleware())
		{
			protected.GET("/auth/me", handleMe)
			protected.POST("/emails", handleSendEmail)
			protected.GET("/emails", handleListEmails)
			protected.GET("/emails/:id", handleGetEmail)
			protected.POST("/emails/:id/resend", handleResendEmail)
			protected.GET("/providers", handleListProviders)
			protected.POST("/providers", handleCreateProvider)
			protected.GET("/services", handleListServices)
			protected.POST("/services", handleCreateService)
			protected.PUT("/services/:id", handleUpdateService)
			protected.DELETE("/services/:id", handleDeleteService)

			// 2FA endpoints
			protected.POST("/auth/setup-2fa/totp", handleSetupTOTP)
			protected.POST("/auth/setup-2fa/totp/verify", handleVerifyTOTPSetup)
			protected.POST("/auth/2fa/totp/verify", handleVerify2FA)
		}
	}

	log.Printf("Starting API server at %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to run API server: %v", err)
	}
}

func handleSendEmail(c *gin.Context) {
	var req SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Save to DB
	email := models.Email{
		Subject:  req.Subject,
		From:     req.From,
		To:       req.To,
		BodyHTML: req.BodyHTML,
		BodyText: req.BodyText,
		Status:   models.EmailStatusPending,
	}

	if req.ServiceID != 0 {
		email.ServiceID = &req.ServiceID
	}

	if err := storage.DB.Create(&email).Error; err != nil {
		log.Printf("Failed to save email to DB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save email"})
		return
	}

	// Create initial audit log
	audit := models.AuditLog{
		EmailID: email.ID,
		Action:  "Received via API",
	}
	storage.DB.Create(&audit)

	// Enqueue for dispatch
	if err := queue.EnqueueEmailSend(email.ID); err != nil {
		log.Printf("Failed to enqueue email: %v", err)
		// We still return OK as we have the email in DB
	}

	c.JSON(http.StatusAccepted, gin.H{
		"id":     email.ID,
		"status": email.Status,
	})
}

func handleListEmails(c *gin.Context) {
	var emails []models.Email
	if err := storage.DB.Preload("Service").Order("created_at desc").Limit(100).Find(&emails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, emails)
}

func handleGetEmail(c *gin.Context) {
	id := c.Param("id")
	var email models.Email
	if err := storage.DB.Preload("AuditLogs").Preload("Service").First(&email, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "email not found"})
		return
	}
	c.JSON(http.StatusOK, email)
}

func handleResendEmail(c *gin.Context) {
	id := c.Param("id")
	uID, _ := strconv.ParseUint(id, 10, 32)
	
	if err := queue.EnqueueEmailSend(uint(uID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	storage.DB.Create(&models.AuditLog{
		EmailID: uint(uID),
		Action:  "Manual Resend Triggered",
	})

	c.JSON(http.StatusOK, gin.H{"status": "enqueued"})
}

func handleListProviders(c *gin.Context) {
	var providers []models.ExternalProvider
	storage.DB.Find(&providers)
	c.JSON(http.StatusOK, providers)
}

func handleCreateProvider(c *gin.Context) {
	var provider models.ExternalProvider
	if err := c.ShouldBindJSON(&provider); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := storage.DB.Save(&provider).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, provider)
}

func handleListServices(c *gin.Context) {
	var services []models.Service
	storage.DB.Find(&services)
	c.JSON(http.StatusOK, services)
}

func handleCreateService(c *gin.Context) {
	var service models.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(service.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}
	service.Password = string(hashed)

	if err := storage.DB.Create(&service).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, service)
}

func handleUpdateService(c *gin.Context) {
	id := c.Param("id")
	var service models.Service
	if err := storage.DB.First(&service, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}

	var updates models.Service
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updates.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(updates.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}
		service.Password = string(hashed)
	}

	service.Name = updates.Name
	service.Username = updates.Username
	service.AllowedIPs = updates.AllowedIPs
	service.IsActive = updates.IsActive

	storage.DB.Save(&service)
	c.JSON(http.StatusOK, service)
}

func handleDeleteService(c *gin.Context) {
	id := c.Param("id")
	storage.DB.Delete(&models.Service{}, id)
	c.JSON(http.StatusNoContent, nil)
}
