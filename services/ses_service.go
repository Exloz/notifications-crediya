package services

import (
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"

	"notifications-lambda/models"
)

// SESService handles SES operations
type SESService struct {
	sesClient *ses.SES
	sender    string
}

// NewSESService creates a new SES service instance
func NewSESService() *SESService {
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(getEnvOrDefault("AWS_REGION", "us-east-1")),
	})
	if err != nil {
		log.Fatalf("Failed to create AWS session: %v", err)
	}

	sender := os.Getenv("SENDER_EMAIL")
	if sender == "" {
		log.Fatal("SENDER_EMAIL environment variable is required")
	}

	return &SESService{
		sesClient: ses.New(sess),
		sender:    sender,
	}
}

// SendEmail sends an email notification via SES
func (s *SESService) SendEmail(emailMessage models.EmailMessage) error {
	input := &ses.SendEmailInput{
		Source: aws.String(s.sender),
		Destination: &ses.Destination{
			ToAddresses: []*string{aws.String(emailMessage.To)},
		},
		Message: &ses.Message{
			Subject: &ses.Content{
				Data: aws.String(emailMessage.Subject),
			},
			Body: &ses.Body{
				Text: &ses.Content{
					Data: aws.String(emailMessage.Body),
				},
			},
		},
	}

	result, err := s.sesClient.SendEmail(input)
	if err != nil {
		return fmt.Errorf("failed to send email via SES: %w", err)
	}

	log.Printf("Email sent via SES with Message ID: %s", *result.MessageId)
	return nil
}
