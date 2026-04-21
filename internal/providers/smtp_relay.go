package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/smtp"

	"github.com/cyapow/email-gateway/internal/models"
)

type SMTPRelayConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type SMTPRelayProvider struct {
	config SMTPRelayConfig
	name   string
}

func NewSMTPRelayProvider(name string, credentials string) (*SMTPRelayProvider, error) {
	var config SMTPRelayConfig
	if err := json.Unmarshal([]byte(credentials), &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal SMTP credentials: %v", err)
	}

	return &SMTPRelayProvider{
		config: config,
		name:   name,
	}, nil
}

func (p *SMTPRelayProvider) Send(ctx context.Context, email *models.Email) error {
	auth := smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
	addr := fmt.Sprintf("%s:%d", p.config.Host, p.config.Port)

	// Simple send for now. In reality, we might want to use a more robust library
	// to handle attachments, different body parts, etc.
	// But since we already have the body parsed in our model, we can reconstruct a simple message.
	
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", email.To, email.Subject, email.BodyText))

	err := smtp.SendMail(addr, auth, email.From, []string{email.To}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email via SMTP relay: %v", err)
	}

	return nil
}

func (p *SMTPRelayProvider) Name() string {
	return p.name
}
