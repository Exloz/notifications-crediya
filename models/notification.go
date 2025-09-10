package models

import (
	"time"
)

// NotificationMessage represents the message structure from SQS
type NotificationMessage struct {
	ApplicationID     string    `json:"applicationId"`
	ClientID          string    `json:"clientId"`
	ClientEmail       string    `json:"clientEmail"`
	NewStatus         int64     `json:"newStatus"`
	DecisionTimestamp time.Time `json:"decisionTimestamp"`
	Amount            float64   `json:"amount"`
	Term              int       `json:"term"`
	LoanTypeID        int64     `json:"loanTypeId"`
}

// EmailMessage represents the email to be sent via SNS
type EmailMessage struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// StatusDescription returns a human-readable description of the loan status
func (n *NotificationMessage) StatusDescription() string {
	switch n.NewStatus {
	case 1:
		return "Pending Review"
	case 2:
		return "Under Review"
	case 3:
		return "Approved"
	case 4:
		return "Rejected"
	default:
		return "Unknown"
	}
}

// IsApproved returns true if the loan was approved
func (n *NotificationMessage) IsApproved() bool {
	return n.NewStatus == 3
}
