package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"notifications-lambda/handlers"
)

func main() {
	lambda.Start(handleSQSEvent)
}

func handleSQSEvent(ctx context.Context, sqsEvent events.SQSEvent) error {
	log.Printf("Processing %d SQS messages", len(sqsEvent.Records))

	for _, message := range sqsEvent.Records {
		log.Printf("Processing message ID: %s", message.MessageId)

		if err := handlers.ProcessNotificationMessage(message.Body); err != nil {
			log.Printf("Error processing message %s: %v", message.MessageId, err)
			return err
		}

		log.Printf("Successfully processed message ID: %s", message.MessageId)
	}

	return nil
}
