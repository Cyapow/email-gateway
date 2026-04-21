package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cyapow/email-gateway/internal/auth"
	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupAPI(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)
	storage.InitTestDB()
	
	r := gin.New()
	v1 := r.Group("/v1")
	{
		protected := v1.Group("")
		protected.Use(AuthMiddleware())
		{
			protected.GET("/services", handleListServices)
			protected.POST("/services", handleCreateService)
		}
	}
	return r
}

func TestServiceHandlers(t *testing.T) {
	r := setupAPI(t)
	token, _ := auth.GenerateToken(1, false)

	t.Run("Create Service", func(t *testing.T) {
		serviceReq := models.Service{
			Name:     "New Service",
			Username: "newuser",
			Password: "newpassword",
		}
		body, _ := json.Marshal(serviceReq)
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/v1/services", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		
		var created models.Service
		json.Unmarshal(w.Body.Bytes(), &created)
		assert.Equal(t, "New Service", created.Name)
		assert.Equal(t, "newuser", created.Username)
		assert.NotEmpty(t, created.Password) // Should be hashed
	})

	t.Run("List Services", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/v1/services", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var services []models.Service
		json.Unmarshal(w.Body.Bytes(), &services)
		assert.Len(t, services, 1)
	})
}
