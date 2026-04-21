package main

import (
	"log"
	"os"

	"github.com/cyapow/email-gateway/internal/api"
	"github.com/cyapow/email-gateway/internal/queue"
	"github.com/cyapow/email-gateway/internal/smtp"
	"github.com/cyapow/email-gateway/internal/storage"
)

func main() {
	log.Println("Initializing Email Gateway...")

	// Initialize Storage
	storage.InitDB()
	storage.Seed()

	// Initialize Queue
	queue.InitQueue()
	defer queue.CloseQueue()

	// Start SMTP Server in a goroutine
	smtpAddr := getEnv("SMTP_ADDR", ":2525")
	go smtp.StartSMTPServer(smtpAddr)

	// Start API Server
	apiAddr := getEnv("API_ADDR", ":8080")
	api.StartAPIServer(apiAddr)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
