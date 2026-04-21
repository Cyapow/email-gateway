package smtp

import (
	"testing"

	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func setupTest(t *testing.T) {
	storage.InitTestDB()
}

func TestSession_Authenticate(t *testing.T) {
	setupTest(t)

	password := "testpassword"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	service := models.Service{
		Name:     "Test Service",
		Username: "testuser",
		Password: string(hashedPassword),
		IsActive: true,
	}
	storage.DB.Create(&service)

	s := &Session{RemoteIP: "127.0.0.1"}

	// Test correct credentials
	err := s.authenticate("testuser", password)
	assert.NoError(t, err)
	assert.NotNil(t, s.Service)
	assert.Equal(t, service.ID, s.Service.ID)

	// Test incorrect password
	s.Service = nil
	err = s.authenticate("testuser", "wrongpassword")
	assert.Error(t, err)
	assert.Nil(t, s.Service)

	// Test incorrect username
	s.Service = nil
	err = s.authenticate("wronguser", password)
	assert.Error(t, err)
	assert.Nil(t, s.Service)

	// Test inactive service
	service2 := models.Service{
		Name:     "Inactive Service",
		Username: "inactive",
		Password: string(hashedPassword),
		IsActive: false,
	}
	storage.DB.Create(&service2)
	storage.DB.Model(&service2).Update("is_active", false)
	s.Service = nil
	err = s.authenticate("inactive", password)
	assert.Error(t, err)
	assert.Nil(t, s.Service)
}

func TestSession_ValidateIP(t *testing.T) {
	setupTest(t)

	t.Run("No restrictions", func(t *testing.T) {
		s := &Session{
			RemoteIP: "192.168.1.1",
			Service: &models.Service{
				AllowedIPs: "",
			},
		}
		err := s.validateIP()
		assert.NoError(t, err)
	})

	t.Run("Specific IP allowed", func(t *testing.T) {
		s := &Session{
			RemoteIP: "192.168.1.1",
			Service: &models.Service{
				AllowedIPs: "192.168.1.1, 10.0.0.1",
			},
		}
		err := s.validateIP()
		assert.NoError(t, err)

		s.RemoteIP = "10.0.0.1"
		err = s.validateIP()
		assert.NoError(t, err)

		s.RemoteIP = "8.8.8.8"
		err = s.validateIP()
		assert.Error(t, err)
	})

	t.Run("CIDR allowed", func(t *testing.T) {
		s := &Session{
			RemoteIP: "192.168.1.50",
			Service: &models.Service{
				AllowedIPs: "192.168.1.0/24",
			},
		}
		err := s.validateIP()
		assert.NoError(t, err)

		s.RemoteIP = "192.168.2.1"
		err = s.validateIP()
		assert.Error(t, err)
	})
}
