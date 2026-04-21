package models

import (
	"time"

	"gorm.io/gorm"
)

type EmailStatus string

const (
	EmailStatusPending EmailStatus = "Pending"
	EmailStatusSent    EmailStatus = "Sent"
	EmailStatusFailed  EmailStatus = "Failed"
)

type User struct {
	gorm.Model
	Email               string `gorm:"uniqueIndex"`
	PasswordHash        string
	TOTPSecret          string
	IsTOTPEnabled       bool `gorm:"default:false"`
	WebAuthnCredentials []byte
	Is2FASetup          bool `gorm:"default:false"`
	LastLoginAt         *time.Time
}

type SystemConfig struct {
	Key   string `gorm:"primaryKey"`
	Value string
}

type Email struct {
	gorm.Model
	ServiceID      *uint `gorm:"index"`
	Service        *Service
	Subject        string `gorm:"index"`
	From           string `gorm:"index"`
	To             string `gorm:"index"`
	BodyHTML       string
	BodyText       string
	S3ContentPath  string      `gorm:"index"`
	Status         EmailStatus `gorm:"index"`
	ProviderUsedID *uint       `gorm:"index"`
	ProviderUsed   *ExternalProvider
	AuditLogs      []AuditLog
}

type Service struct {
	gorm.Model
	Name       string `gorm:"index"`
	Username   string `gorm:"uniqueIndex"`
	Password   string // Hashed
	AllowedIPs string // Comma-separated list/CIDR
	IsActive   bool   `gorm:"default:true"`
}

type ExternalProvider struct {
	gorm.Model
	Name        string `gorm:"uniqueIndex"`
	Type        string // mailgun, sendgrid, mailersend, smtp
	APIKey      string
	Credentials string // JSON or other format for extra config
	Priority    int    `gorm:"default:1"`
	IsActive    bool   `gorm:"default:true"`
}

type AuditLog struct {
	gorm.Model
	EmailID      uint `gorm:"index"`
	Action       string
	ErrorDetails string
}
