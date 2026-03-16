package events

import (
	"encoding/json"
	"time"
)

const (
	UserCreatedEventType  = "user.created"
	OrderCreatedEventType = "order.created"
)

type Metadata struct {
	Source        string `json:"source"`
	CorrelationID string `json:"correlation_id"`
	Attempt       int    `json:"attempt"`
}

type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Metadata   Metadata        `json:"metadata"`
	Payload    json.RawMessage `json:"payload"`
}

type UserCreatedPayload struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type OrderCreatedPayload struct {
	OrderID string  `json:"order_id"`
	UserID  string  `json:"user_id"`
	Email   string  `json:"email"`
	Amount  float64 `json:"amount"`
}