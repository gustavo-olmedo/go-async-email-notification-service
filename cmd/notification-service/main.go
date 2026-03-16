package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"

	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/config"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/events"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/mailer"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/models"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/queue"
)

func main() {
	cfg := config.Load()

	mainQueue := queue.NewClient(cfg.AWSRegion, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, cfg.AWSEndpointURL, cfg.SQSMainQueueURL)
	retryQueue := queue.NewClient(cfg.AWSRegion, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, cfg.AWSEndpointURL, cfg.SQSRetryQueueURL)
	dlqQueue := queue.NewClient(cfg.AWSRegion, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, cfg.AWSEndpointURL, cfg.SQSDLQQueueURL)
	m := mailer.New(cfg.EmailSender)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("notification-service starting with workers=%d max_attempts=%d", cfg.NotificationWorkers, cfg.MaxAttempts)

	for i := 0; i < cfg.NotificationWorkers; i++ {
		go pollQueue(ctx, "main", mainQueue, retryQueue, dlqQueue, m, cfg.MaxAttempts)
		go pollQueue(ctx, "retry", retryQueue, retryQueue, dlqQueue, m, cfg.MaxAttempts)
	}

	<-ctx.Done()
	log.Println("notification-service shutting down")
}

func pollQueue(
	ctx context.Context,
	queueName string,
	sourceQueue *queue.Client,
	retryQueue *queue.Client,
	dlqQueue *queue.Client,
	m *mailer.Mailer,
	maxAttempts int,
) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		messages, err := sourceQueue.Receive(ctx, 1, 30, 10)
		if err != nil {
			log.Printf("poll error queue=%s err=%v", queueName, err)
			time.Sleep(2 * time.Second)
			continue
		}

		if len(messages) == 0 {
			continue
		}

		for _, msg := range messages {
			if err := handleMessage(ctx, queueName, msg, sourceQueue, retryQueue, dlqQueue, m, maxAttempts); err != nil {
				log.Printf("handle message error queue=%s err=%v", queueName, err)
			}
		}
	}
}

func handleMessage(
	ctx context.Context,
	queueName string,
	msg sqstypes.Message,
	sourceQueue *queue.Client,
	retryQueue *queue.Client,
	dlqQueue *queue.Client,
	m *mailer.Mailer,
	maxAttempts int,
) error {
	if msg.Body == nil || msg.ReceiptHandle == nil {
		return nil
	}

	var event events.Event
	if err := json.Unmarshal([]byte(*msg.Body), &event); err != nil {
		log.Printf("invalid message body, sending to dlq: %v", err)
		return sourceQueue.Delete(ctx, *msg.ReceiptHandle)
	}

	attemptNumber := event.Metadata.Attempt + 1

	to, subject, body, err := buildEmailFromEvent(event)
	if err != nil {
		logAttempt(models.DeliveryAttempt{
			EventID:     event.ID,
			EventType:   event.Type,
			Queue:       queueName,
			Attempt:     attemptNumber,
			Destination: "",
			Success:     false,
			Error:       err.Error(),
			ProcessedAt: time.Now().UTC(),
		})

		event.Metadata.Attempt = attemptNumber
		_ = dlqQueue.Publish(ctx, event, 0)
		return sourceQueue.Delete(ctx, *msg.ReceiptHandle)
	}

	err = m.Send(ctx, to, subject, body)
	if err == nil {
		logAttempt(models.DeliveryAttempt{
			EventID:     event.ID,
			EventType:   event.Type,
			Queue:       queueName,
			Attempt:     attemptNumber,
			Destination: to,
			Success:     true,
			ProcessedAt: time.Now().UTC(),
		})
		return sourceQueue.Delete(ctx, *msg.ReceiptHandle)
	}

	logAttempt(models.DeliveryAttempt{
		EventID:     event.ID,
		EventType:   event.Type,
		Queue:       queueName,
		Attempt:     attemptNumber,
		Destination: to,
		Success:     false,
		Error:       err.Error(),
		ProcessedAt: time.Now().UTC(),
	})

	event.Metadata.Attempt = attemptNumber

	if attemptNumber >= maxAttempts {
		if err := dlqQueue.Publish(ctx, event, 0); err != nil {
			return err
		}
		return sourceQueue.Delete(ctx, *msg.ReceiptHandle)
	}

	delay := retryDelay(attemptNumber)
	if err := retryQueue.Publish(ctx, event, delay); err != nil {
		return err
	}

	return sourceQueue.Delete(ctx, *msg.ReceiptHandle)
}

func retryDelay(attempt int) int32 {
	switch attempt {
	case 1:
		return 5
	case 2:
		return 15
	default:
		return 30
	}
}

func buildEmailFromEvent(event events.Event) (to, subject, body string, err error) {
	switch event.Type {
	case events.UserCreatedEventType:
		var payload events.UserCreatedPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return "", "", "", err
		}
		return payload.Email,
			"Welcome to our platform",
			"Hi " + payload.Name + ", your account has been created successfully.",
			nil

	case events.OrderCreatedEventType:
		var payload events.OrderCreatedPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return "", "", "", err
		}
		return payload.Email,
			"Order confirmation",
			"Your order " + payload.OrderID + " was created successfully.",
			nil

	default:
		return "", "", "", errUnknownEventType(event.Type)
	}
}

type unknownEventTypeError struct {
	eventType string
}

func (e unknownEventTypeError) Error() string {
	return "unknown event type: " + e.eventType
}

func errUnknownEventType(eventType string) error {
	return unknownEventTypeError{eventType: eventType}
}

func logAttempt(attempt models.DeliveryAttempt) {
	b, err := json.Marshal(attempt)
	if err != nil {
		log.Printf("failed to marshal delivery attempt: %v", err)
		return
	}
	log.Println(string(b))
}