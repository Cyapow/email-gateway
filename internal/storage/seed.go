package storage

import (
	"log"
	"os"

	"github.com/cyapow/email-gateway/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func Seed() {
	SeedAdminUser()
	SeedSystemConfig()
}

func SeedAdminUser() {
	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")

	if email == "" || password == "" {
		log.Println("ADMIN_EMAIL or ADMIN_PASSWORD not set, skipping admin seeding")
		return
	}

	var count int64
	DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Failed to hash admin password: %v", err)
		return
	}

	user := models.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		Is2FASetup:   false, // Initial user needs to setup 2FA
	}

	if err := DB.Create(&user).Error; err != nil {
		log.Printf("Failed to seed admin user: %v", err)
	} else {
		log.Printf("Admin user %s seeded successfully", email)
	}
}

func SeedSystemConfig() {
	configs := map[string]string{
		"AUTH_EMAIL_ENABLED":     "true",
		"AUTH_GOOGLE_ENABLED":    "false",
		"AUTH_GITHUB_ENABLED":    "false",
		"AUTH_MICROSOFT_ENABLED": "false",
	}

	for k, v := range configs {
		var cfg models.SystemConfig
		if err := DB.Where("key = ?", k).First(&cfg).Error; err != nil {
			DB.Create(&models.SystemConfig{Key: k, Value: v})
		}
	}
}
