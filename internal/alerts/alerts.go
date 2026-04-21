package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func TriggerAlert(message string) {
	webhookURL := os.Getenv("ALERT_WEBHOOK_URL")
	if webhookURL == "" {
		log.Printf("ALERT: %s (Webhook URL not set)", message)
		return
	}

	payload := map[string]string{
		"text": fmt.Sprintf("🚨 *Email Gateway Alert*\n%s", message),
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Failed to trigger alert: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		log.Printf("Alert webhook returned status: %d", resp.StatusCode)
	}
}
