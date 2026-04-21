package smtp

import (
	"bytes"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/queue"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"github.com/jhillyerd/enmime"
	"golang.org/x/crypto/bcrypt"
)

// Backend implements smtp.Backend
type Backend struct{}

func (be *Backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	host, _, _ := net.SplitHostPort(c.Conn().RemoteAddr().String())
	return &Session{RemoteIP: host}, nil
}

// Session implements smtp.Session
type Session struct {
	From      string
	To        []string
	Service   *models.Service
	RemoteIP  string
}

func (s *Session) Auth(mechanism string) (sasl.Server, error) {
	switch mechanism {
	case "PLAIN":
		return sasl.NewPlainServer(func(identity, username, password string) error {
			return s.authenticate(username, password)
		}), nil
	default:
		return nil, smtp.ErrAuthUnknownMechanism
	}
}

func (s *Session) authenticate(username, password string) error {
	var service models.Service
	if err := storage.DB.Where("username = ? AND is_active = ?", username, true).First(&service).Error; err != nil {
		return errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(service.Password), []byte(password)); err != nil {
		return errors.New("invalid credentials")
	}

	s.Service = &service

	// Validate IP after successful auth
	if err := s.validateIP(); err != nil {
		log.Printf("IP validation failed for service %s: %v", service.Name, err)
		return err
	}

	return nil
}

func (s *Session) validateIP() error {
	if s.Service == nil {
		return errors.New("authentication required")
	}
	if s.Service.AllowedIPs == "" {
		return nil // No restriction
	}
	allowedIPs := strings.Split(s.Service.AllowedIPs, ",")
	clientIP := net.ParseIP(s.RemoteIP)
	for _, allowed := range allowedIPs {
		allowed = strings.TrimSpace(allowed)
		if allowed == "" {
			continue
		}
		if allowed == s.RemoteIP {
			return nil
		}
		// Also support CIDR
		_, ipnet, err := net.ParseCIDR(allowed)
		if err == nil {
			if ipnet.Contains(clientIP) {
				return nil
			}
		}
	}
	return errors.New("IP address not allowed")
}

func (s *Session) Mail(from string, opts *smtp.MailOptions) error {
	if s.Service == nil {
		return errors.New("authentication required")
	}
	s.From = from
	return nil
}

func (s *Session) Rcpt(to string, opts *smtp.RcptOptions) error {
	s.To = append(s.To, to)
	return nil
}

func (s *Session) Data(r io.Reader) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	// Parse the email
	env, err := enmime.ReadEnvelope(bytes.NewReader(b))
	if err != nil {
		log.Printf("Failed to parse email: %v", err)
		return errors.New("failed to parse email")
	}

	// Save to DB
	for _, to := range s.To {
		email := models.Email{
			ServiceID: &s.Service.ID,
			Subject:   env.GetHeader("Subject"),
			From:      s.From,
			To:        to,
			BodyHTML:  env.HTML,
			BodyText:  env.Text,
			Status:    models.EmailStatusPending,
		}

		if err := storage.DB.Create(&email).Error; err != nil {
			log.Printf("Failed to save email to DB: %v", err)
			return errors.New("failed to save email")
		}

		// Create initial audit log
		audit := models.AuditLog{
			EmailID: email.ID,
			Action:  "Received via SMTP",
		}
		storage.DB.Create(&audit)

		// Enqueue for dispatch
		if err := queue.EnqueueEmailSend(email.ID); err != nil {
			log.Printf("Failed to enqueue email: %v", err)
			// We still return OK to the client as we have the email in DB
		}
	}

	return nil
}

func (s *Session) Reset() {
	s.From = ""
	s.To = nil
}

func (s *Session) Logout() error {
	return nil
}

func StartSMTPServer(addr string) {
	be := &Backend{}

	s := smtp.NewServer(be)

	s.Addr = addr
	s.Domain = "localhost"
	s.ReadTimeout = 10 * time.Second
	s.WriteTimeout = 10 * time.Second
	s.MaxMessageBytes = 1024 * 1024 * 10 // 10MB
	s.MaxRecipients = 50
	s.AllowInsecureAuth = true

	// Load TLS config if certificates are provided
	certFile := os.Getenv("SMTP_TLS_CERT")
	keyFile := os.Getenv("SMTP_TLS_KEY")
	if certFile != "" && keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Printf("Failed to load TLS certificates: %v", err)
		} else {
			s.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}}
		}
	}

	log.Printf("Starting SMTP server at %s", addr)
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
