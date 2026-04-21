package queue

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hibiken/asynq"
)

const (
	TypeEmailSend = "email:send"
)

type EmailSendPayload struct {
	EmailID uint
}

var Client *asynq.Client

func InitQueue() {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	Client = asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
}

func CloseQueue() {
	if Client != nil {
		Client.Close()
	}
}

func EnqueueEmailSend(emailID uint) error {
	if Client == nil {
		// For testing or when queue is disabled
		return nil
	}
	payload, err := json.Marshal(EmailSendPayload{EmailID: emailID})
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	task := asynq.NewTask(TypeEmailSend, payload)
	_, err = Client.Enqueue(task)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %v", err)
	}

	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
