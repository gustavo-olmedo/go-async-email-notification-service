package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/config"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/events"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/models"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/queue"
	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/store"
)

type application struct {
	store     *store.MemoryStore
	queue     *queue.Client
	serviceID string
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type createOrderRequest struct {
	UserID string  `json:"user_id"`
	Email  string  `json:"email"`
	Amount float64 `json:"amount"`
}

func main() {
	cfg := config.Load()

	app := &application{
		store:     store.NewMemoryStore(),
		queue:     queue.NewClient(cfg.AWSRegion, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, cfg.AWSEndpointURL, cfg.SQSMainQueueURL),
		serviceID: "api-service",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", app.healthz)
	mux.HandleFunc("POST /users", app.createUser)
	mux.HandleFunc("POST /orders", app.createOrder)

	server := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api-service listening on :%s", cfg.APIPort)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func (app *application) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": app.serviceID,
	})
}

func (app *application) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Email == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}

	user := models.User{
		ID:        uuid.NewString(),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now().UTC(),
	}

	app.store.SaveUser(user)

	payload, err := json.Marshal(events.UserCreatedPayload{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to marshal event payload")
		return
	}

	event := events.Event{
		ID:         uuid.NewString(),
		Type:       events.UserCreatedEventType,
		OccurredAt: time.Now().UTC(),
		Metadata: events.Metadata{
			Source:        app.serviceID,
			CorrelationID: uuid.NewString(),
			Attempt:       0,
		},
		Payload: payload,
	}

	if err := app.queue.Publish(context.Background(), event, 0); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to publish event")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.UserID == "" || req.Email == "" || req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "user_id, email, and positive amount are required")
		return
	}

	order := models.Order{
		ID:        uuid.NewString(),
		UserID:    req.UserID,
		Email:     req.Email,
		Amount:    req.Amount,
		CreatedAt: time.Now().UTC(),
	}

	app.store.SaveOrder(order)

	payload, err := json.Marshal(events.OrderCreatedPayload{
		OrderID: order.ID,
		UserID:  order.UserID,
		Email:   order.Email,
		Amount:  order.Amount,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to marshal event payload")
		return
	}

	event := events.Event{
		ID:         uuid.NewString(),
		Type:       events.OrderCreatedEventType,
		OccurredAt: time.Now().UTC(),
		Metadata: events.Metadata{
			Source:        app.serviceID,
			CorrelationID: uuid.NewString(),
			Attempt:       0,
		},
		Payload: payload,
	}

	if err := app.queue.Publish(context.Background(), event, 0); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to publish event")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s completed in %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}