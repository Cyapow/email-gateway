package storage

import (
	"fmt"
	"log"
	"os"

	"github.com/cyapow/email-gateway/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "email_gateway"),
		getEnv("DB_PORT", "5432"),
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Auto-migrate models
	err = DB.AutoMigrate(&models.Email{}, &models.ExternalProvider{}, &models.AuditLog{}, &models.Service{}, &models.User{}, &models.SystemConfig{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func InitTestDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to test database: %v", err)
	}

	// Auto-migrate models
	err = DB.AutoMigrate(&models.Email{}, &models.ExternalProvider{}, &models.AuditLog{}, &models.Service{}, &models.User{}, &models.SystemConfig{})
	if err != nil {
		log.Fatalf("failed to migrate test database: %v", err)
	}
}
