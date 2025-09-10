package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"notifications-lambda/models"
	"notifications-lambda/services"
)

// ProcessNotificationMessage processes a single SQS message
func ProcessNotificationMessage(messageBody string) error {
	log.Printf("Processing notification message: %s", messageBody)

	// Parse the SQS message
	var notification models.NotificationMessage
	if err := json.Unmarshal([]byte(messageBody), &notification); err != nil {
		return fmt.Errorf("failed to parse notification message: %w", err)
	}

	// Basic validation: ensure we have a non-empty recipient email
	notification.ClientEmail = strings.TrimSpace(notification.ClientEmail)
	if notification.ClientEmail == "" {
		return fmt.Errorf("invalid message: clientEmail is empty")
	}

	log.Printf("Parsed notification: ApplicationID=%s, ClientID=%s, Status=%d",
		notification.ApplicationID, notification.ClientID, notification.NewStatus)

	// Create email message
	emailMessage := createEmailMessage(notification)

	// Send email via SNS (existing)
	snsService := services.NewSNSService()
	if err := snsService.SendEmail(emailMessage); err != nil {
		log.Printf("Failed to send email via SNS: %v", err)
	}

	// Send email via SES (new - dynamic recipient)
	sesService := services.NewSESService()
	if err := sesService.SendEmail(emailMessage); err != nil {
		log.Printf("Failed to send email via SES: %v", err)
		return fmt.Errorf("failed to send email notification via SES: %w", err)
	}

	log.Printf("Email notification sent successfully to %s", notification.ClientEmail)
	return nil
}

func createEmailMessage(notification models.NotificationMessage) models.EmailMessage {
	subject := fmt.Sprintf("CrediYa - Loan Application %s - %s",
		notification.StatusDescription(), notification.ApplicationID)

	var body string
	if notification.IsApproved() {
		body = fmt.Sprintf(`Dear Customer,

Congratulations! Your loan application has been APPROVED.

Application Details:
- Application ID: %s
- Amount: $%.2f
- Term: %d months
- Loan Type ID: %d
- Decision Date: %s

Your loan has been approved and the funds will be processed according to our standard procedures.

Thank you for choosing our service!

Best regards,
CrediYa Team`,
			notification.ApplicationID,
			notification.Amount,
			notification.Term,
			notification.LoanTypeID,
			notification.DecisionTimestamp.Format("2006-01-02 15:04:05"))
	} else {
		body = fmt.Sprintf(`Dear Customer,

We regret to inform you that your loan application has been REJECTED.

Application Details:
- Application ID: %s
- Amount: $%.2f
- Term: %d months
- Loan Type ID: %d
- Decision Date: %s

We appreciate your interest in our loan services. You may apply again in the future.

Thank you for your understanding.

Best regards,
CrediYa Team`,
			notification.ApplicationID,
			notification.Amount,
			notification.Term,
			notification.LoanTypeID,
			notification.DecisionTimestamp.Format("2006-01-02 15:04:05"))
	}

	return models.EmailMessage{
		To:      notification.ClientEmail,
		Subject: subject,
		Body:    body,
	}
}
