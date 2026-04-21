package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/cyapow/email-gateway/internal/alerts"
	"github.com/cyapow/email-gateway/internal/models"
	"github.com/cyapow/email-gateway/internal/providers"
	"github.com/cyapow/email-gateway/internal/storage"
	"github.com/hibiken/asynq"
)

type Worker struct {
	server *asynq.Server
}

func NewWorker() *Worker {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"default": 1,
			},
		},
	)

	return &Worker{
		server: srv,
	}
}

func (w *Worker) Start() {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeEmailSend, HandleEmailSendTask)

	if err := w.server.Run(mux); err != nil {
		log.Fatalf("could not run server: %v", err)
	}
}

func HandleEmailSendTask(ctx context.Context, t *asynq.Task) error {
	var payload EmailSendPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %v", err)
	}

	// Fetch email from DB
	var email models.Email
	if err := storage.DB.First(&email, payload.EmailID).Error; err != nil {
		return fmt.Errorf("failed to fetch email: %v", err)
	}

	// For now, we'll pick the first active provider from the database
	var extProvider models.ExternalProvider
	if err := storage.DB.Where("is_active = ?", true).Order("priority asc").First(&extProvider).Error; err != nil {
		log.Printf("No active providers found. Retrying later.")
		return fmt.Errorf("no active providers")
	}

	// Instantiate the provider
	var p providers.Provider
	var err error
	switch extProvider.Type {
	case "smtp":
		p, err = providers.NewSMTPRelayProvider(extProvider.Name, extProvider.Credentials)
	default:
		return fmt.Errorf("unknown provider type: %s", extProvider.Type)
	}

	if err != nil {
		return fmt.Errorf("failed to instantiate provider: %v", err)
	}

	// Update email with provider ID
	email.ProviderUsedID = &extProvider.ID
	storage.DB.Save(&email)

	// Send email
	err = p.Send(ctx, &email)
	if err != nil {
		// Log failure
		storage.DB.Create(&models.AuditLog{
			EmailID:      email.ID,
			Action:       "Dispatch Failed",
			ErrorDetails: err.Error(),
		})

		email.Status = models.EmailStatusFailed
		storage.DB.Save(&email)

		// Check if we should alert (e.g. after 3 failures)
		var failCount int64
		storage.DB.Model(&models.AuditLog{}).Where("email_id = ? AND action = ?", email.ID, "Dispatch Failed").Count(&failCount)
		if failCount >= 3 {
			alerts.TriggerAlert(fmt.Sprintf("Email %d (Subject: %s) failed %d times. Last error: %s", email.ID, email.Subject, failCount, err.Error()))
		}

		return fmt.Errorf("failed to send email: %v", err)
	}

	// Log success
	storage.DB.Create(&models.AuditLog{
		EmailID: email.ID,
		Action:  "Dispatched Successfully",
	})

	email.Status = models.EmailStatusSent
	storage.DB.Save(&email)

	return nil
}
