package main

import (
	"context"
	"log"

	"github.com/cyapow/email-gateway/internal/queue"
	"github.com/cyapow/email-gateway/internal/storage"
)

func main() {
	log.Println("Starting Email Gateway Worker...")

	// Initialize Storage
	storage.InitDB()

	// Start Retention Worker in a goroutine
	go storage.RunRetentionWorker(context.Background())

	// Start Queue Worker
	worker := queue.NewWorker()
	worker.Start()
}
