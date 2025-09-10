package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"

	"notifications-lambda/models"
)

// SNSService handles SNS operations
type SNSService struct {
	snsClient *sns.SNS
	topicArn  string
}

// NewSNSService creates a new SNS service instance
func NewSNSService() *SNSService {
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(getEnvOrDefault("AWS_REGION", "us-east-1")),
	})
	if err != nil {
		log.Fatalf("Failed to create AWS session: %v", err)
	}

	topicArn := os.Getenv("SNS_TOPIC_ARN")
	if topicArn == "" {
		log.Fatal("SNS_TOPIC_ARN environment variable is required")
	}

	return &SNSService{
		snsClient: sns.New(sess),
		topicArn:  topicArn,
	}
}

// SendEmail sends an email notification via SNS
func (s *SNSService) SendEmail(emailMessage models.EmailMessage) error {
	// Create the email payload
	emailPayload := map[string]interface{}{
		"to":      emailMessage.To,
		"subject": emailMessage.Subject,
		"body":    emailMessage.Body,
	}

	// Convert to JSON
	messageBytes, err := json.Marshal(emailPayload)
	if err != nil {
		return fmt.Errorf("failed to marshal email message: %w", err)
	}

    // Build message attributes (only include 'email' if non-empty)
    attrs := map[string]*sns.MessageAttributeValue{
        "type": {
            DataType:    aws.String("String"),
            StringValue: aws.String("loan-notification"),
        },
    }
    if to := strings.TrimSpace(emailMessage.To); to != "" {
        attrs["email"] = &sns.MessageAttributeValue{
            DataType:    aws.String("String"),
            StringValue: aws.String(to),
        }
    }

    // Publish to SNS topic
    input := &sns.PublishInput{
        TopicArn:         aws.String(s.topicArn),
        Message:          aws.String(string(messageBytes)),
        MessageAttributes: attrs,
    }

	result, err := s.snsClient.Publish(input)
	if err != nil {
		return fmt.Errorf("failed to publish message to SNS: %w", err)
	}

	log.Printf("Message published to SNS with ID: %s", *result.MessageId)
	return nil
}

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
