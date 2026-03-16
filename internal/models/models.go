package models

import "time"

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Order struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

type DeliveryAttempt struct {
	EventID     string    `json:"event_id"`
	EventType   string    `json:"event_type"`
	Queue       string    `json:"queue"`
	Attempt     int       `json:"attempt"`
	Destination string    `json:"destination"`
	Success     bool      `json:"success"`
	Error       string    `json:"error,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`
}