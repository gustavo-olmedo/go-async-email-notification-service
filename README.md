# Async Email Notification Service

A small event-driven Go project with asynchronous communication between services using Amazon SQS.

## Overview

Event-driven architecture in Go:

- one service creates users or orders
- another service sends email notifications asynchronously through a queue
- failed delivery attempts are retried
- delivery attempts are logged
- messages are acknowledged only after successful processing or rerouting

It includes:

- producer/consumer fundamentals
- service decoupling
- retries
- message acknowledgment
- at-least-once delivery
- Infrastructure as Code with Terraform
- local AWS emulation with LocalStack

---

## Architecture

There are two services:

### `api-service`

Responsible for:

- receiving HTTP requests
- creating users or orders
- publishing domain events to SQS

It publishes:

- `user.created`
- `order.created`

### `notification-service`

Responsible for:

- consuming messages from the queue
- extracting the recipient email from each event payload
- simulating email sending
- retrying failed deliveries
- moving permanently failed messages to the dead-letter queue
- logging delivery attempts

The actual email address is provided by the API in the event payload and is used later by the `notification-service` when it consumes the message from SQS and attempts to send the notification.

### Queues

- **main queue**: receives new events from the API
- **retry queue**: receives events that failed and should be retried later
- **DLQ**: receives events that exceeded the max retry limit

---

## Project structure

```text
async-email-notification-service/
├── .env.example
├── .gitignore
├── Makefile
├── docker-compose.yml
├── go.mod
├── cmd/
│   ├── api-service/
│   │   └── main.go
│   └── notification-service/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── events/
│   │   └── events.go
│   ├── mailer/
│   │   └── mailer.go
│   ├── models/
│   │   └── models.go
│   ├── queue/
│   │   └── sqs.go
│   └── store/
│       └── memory.go
└── infra/
    └── terraform/
        ├── main.tf
        ├── outputs.tf
        ├── terraform.tfvars.example
        └── variables.tf
```

## Tech stack

- Go
- Amazon SQS
- LocalStack
- Terraform
- Docker Compose

---

## Features

- `POST /users` creates a user and publishes `user.created`
- `POST /orders` creates an order and publishes `order.created`
- asynchronous notification processing
- simulated email sending
- retry queue
- dead-letter queue
- structured delivery attempt logging
- Terraform-managed SQS infrastructure
- LocalStack support for local development

---

## How the flow works

1. A client calls the API.
2. The `api-service` validates the request and creates the user or order.
3. The `api-service` publishes an event to the main queue.
4. The `notification-service` polls the main queue.
5. It reads the event, extracts the recipient email from the payload, and tries to send an email.
6. If sending succeeds, the message is deleted from the queue.
7. If sending fails, the event is published to the retry queue.
8. If the retry limit is exceeded, the event is sent to the DLQ.

Note: email delivery is currently simulated in this project. The mailer logs the send attempt and intentionally fails for addresses containing `fail` so the retry and DLQ behavior can be tested.

---

## Event examples

### `user.created`

```json
{
  "id": "event-123",
  "type": "user.created",
  "occurred_at": "2026-03-16T10:00:00Z",
  "metadata": {
    "source": "api-service",
    "correlation_id": "corr-123",
    "attempt": 0
  },
  "payload": {
    "user_id": "user-123",
    "name": "Alice",
    "email": "alice@example.com"
  }
}
```

### `order.created`

```json
{
  "id": "event-456",
  "type": "order.created",
  "occurred_at": "2026-03-16T10:05:00Z",
  "metadata": {
    "source": "api-service",
    "correlation_id": "corr-456",
    "attempt": 0
  },
  "payload": {
    "order_id": "order-123",
    "user_id": "user-123",
    "email": "alice@example.com",
    "amount": 49.9
  }
}
```

---

## API endpoints

### Health check

```sh
curl http://localhost:8080/healthz
```

Response:

```json
{
  "status": "ok",
  "service": "api-service"
}
```

### Create user

```sh
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com"
  }'
```

Response:

```json
{
  "id": "generated-user-id",
  "name": "Alice",
  "email": "alice@example.com",
  "created_at": "2026-03-16T10:00:00Z"
}
```

### Create order

```sh
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "email": "alice@example.com",
    "amount": 49.9
  }'
```

Response:

```json
{
  "id": "generated-order-id",
  "user_id": "user-123",
  "email": "alice@example.com",
  "amount": 49.9,
  "created_at": "2026-03-16T10:05:00Z"
}
```

---

## Requirements

Make sure you have installed:

- Go
- Docker
- Docker Compose
- AWS CLI
- Terraform

---

## Environment variables

Example `.env`:

```dotenv
APP_ENV=local

AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
AWS_ENDPOINT_URL=http://localhost:4566

API_PORT=8080

NOTIFICATION_POLL_SECONDS=2
NOTIFICATION_WORKERS=2
MAX_ATTEMPTS=3
EMAIL_SENDER=no-reply@example.com

SQS_MAIN_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-main
SQS_RETRY_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-retry
SQS_DLQ_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-dlq
```

Note: if you are using LocalStack and `aws sqs list-queues` returns queue URLs with `sqs.us-east-1.localhost.localstack.cloud`, use those exact values in `.env`.

---

## Running with Terraform

1. Start LocalStack

   ```sh
   make up
   ```

2. Initialize and apply Terraform

   ```sh
   make tf-init
   make tf-apply
   ```

3. Create `.env`

   ```sh
   cp .env.example .env
   ```

4. Load environment variables

   ```sh
   export $(grep -v '^#' .env | xargs)
   ```

5. Run the API service

   ```sh
   make api
   ```

6. Run the notification service

   In another terminal:

   ```sh
   make notifier
   ```

---

## Running without Terraform

You can also create the queues manually in LocalStack.

1. Start LocalStack

   ```sh
   make up
   ```

2. Create queues manually

   ```sh
   aws --endpoint-url=http://localhost:4566 sqs create-queue \
     --queue-name async-email-notification-service-main

   aws --endpoint-url=http://localhost:4566 sqs create-queue \
     --queue-name async-email-notification-service-retry

   aws --endpoint-url=http://localhost:4566 sqs create-queue \
     --queue-name async-email-notification-service-dlq
   ```

3. Verify queues

   ```sh
   aws --endpoint-url=http://localhost:4566 sqs list-queues
   ```

4. Copy the returned queue URLs into `.env`

   For example:

   ```dotenv
   SQS_MAIN_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-main
   SQS_RETRY_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-retry
   SQS_DLQ_QUEUE_URL=http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/async-email-notification-service-dlq
   ```

5. Load environment variables

   ```sh
   export $(grep -v '^#' .env | xargs)
   ```

6. Run the services

   ```sh
   make api
   make notifier
   ```

---

## Testing the application

### Health check

```sh
curl http://localhost:8080/healthz
```

### Create a user

```sh
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com"
  }'
```

### Create an order

```sh
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "email": "alice@example.com",
    "amount": 49.90
  }'
```

### Test retries

The mock mailer fails for email addresses containing `fail`.

```sh
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Retry Demo",
    "email": "retry-fail@example.com"
  }'
```

Expected behavior:

- first attempt fails
- message is sent to retry queue
- retries happen with delay
- after max attempts, the message goes to the DLQ

---

## Makefile commands

```make
make up         # start LocalStack
make down       # stop LocalStack
make logs       # show docker logs
make tf-init    # terraform init
make tf-apply   # terraform apply
make tf-destroy # terraform destroy
make tidy       # go mod tidy
make api        # run api-service
make notifier   # run notification-service
```
