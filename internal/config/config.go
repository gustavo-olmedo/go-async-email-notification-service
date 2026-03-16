package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppEnv                 string
	AWSRegion              string
	AWSAccessKeyID         string
	AWSSecretAccessKey     string
	AWSEndpointURL         string
	APIPort                string
	SQSMainQueueURL        string
	SQSRetryQueueURL       string
	SQSDLQQueueURL         string
	NotificationWorkers    int
	NotificationPollSecond int
	MaxAttempts            int
	EmailSender            string
}

func Load() Config {
	return Config{
		AppEnv:                 getEnv("APP_ENV", "local"),
		AWSRegion:              getEnv("AWS_REGION", "eu-west-1"),
		AWSAccessKeyID:         getEnv("AWS_ACCESS_KEY_ID", "test"),
		AWSSecretAccessKey:     getEnv("AWS_SECRET_ACCESS_KEY", "test"),
		AWSEndpointURL:         getEnv("AWS_ENDPOINT_URL", "http://localhost:4566"),
		APIPort:                getEnv("API_PORT", "8080"),
		SQSMainQueueURL:        getEnv("SQS_MAIN_QUEUE_URL", "http://localhost:4566/000000000000/async-email-notification-service-main"),
		SQSRetryQueueURL:       getEnv("SQS_RETRY_QUEUE_URL", "http://localhost:4566/000000000000/async-email-notification-service-retry"),
		SQSDLQQueueURL:         getEnv("SQS_DLQ_QUEUE_URL", "http://localhost:4566/000000000000/async-email-notification-service-dlq"),
		NotificationWorkers:    getEnvAsInt("NOTIFICATION_WORKERS", 2),
		NotificationPollSecond: getEnvAsInt("NOTIFICATION_POLL_SECONDS", 2),
		MaxAttempts:            getEnvAsInt("MAX_ATTEMPTS", 3),
		EmailSender:            getEnv("EMAIL_SENDER", "no-reply@example.com"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}