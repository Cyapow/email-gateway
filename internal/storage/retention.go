package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/cyapow/email-gateway/internal/models"
)

func RunRetentionWorker(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processRetention()
		}
	}
}

func processRetention() {
	log.Println("Starting data retention process...")

	// Find emails older than 12 months that are not yet archived
	twelveMonthsAgo := time.Now().AddDate(-1, 0, 0)
	var emails []models.Email
	err := DB.Where("created_at < ? AND s3_content_path = ?", twelveMonthsAgo, "").Find(&emails).Error
	if err != nil {
		log.Printf("Failed to fetch emails for retention: %v", err)
		return
	}

	if len(emails) == 0 {
		log.Println("No emails to archive.")
		return
	}

	// Initialize S3 client
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Printf("Failed to load AWS config: %v", err)
		return
	}
	s3Client := s3.NewFromConfig(cfg)
	bucket := os.Getenv("S3_BUCKET_NAME")

	for _, email := range emails {
		err := archiveEmail(context.TODO(), s3Client, bucket, &email)
		if err != nil {
			log.Printf("Failed to archive email %d: %v", email.ID, err)
		}
	}

	log.Printf("Retention process completed. Archived %d emails.", len(emails))
}

func archiveEmail(ctx context.Context, client *s3.Client, bucket string, email *models.Email) error {
	content := map[string]string{
		"html": email.BodyHTML,
		"text": email.BodyText,
	}
	body, _ := json.Marshal(content)

	key := fmt.Sprintf("archived-emails/%d-%s.json", email.ID, email.CreatedAt.Format("2006-01-02"))

	_, err := client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   strings.NewReader(string(body)),
	})
	if err != nil {
		return err
	}

	// Update DB: store S3 path and clear body fields
	email.S3ContentPath = key
	email.BodyHTML = ""
	email.BodyText = ""
	
	if err := DB.Save(email).Error; err != nil {
		return fmt.Errorf("failed to update email after archiving: %v", err)
	}

	DB.Create(&models.AuditLog{
		EmailID: email.ID,
		Action:  "Archived to S3",
	})

	return nil
}
