APP_NAME=go-async-email-notification-service

.PHONY: up down logs tf-init tf-apply tf-destroy api notifier tidy

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

tf-init:
	cd infra/terraform && terraform init

tf-apply:
	cd infra/terraform && terraform apply -auto-approve

tf-destroy:
	cd infra/terraform && terraform destroy -auto-approve

tidy:
	go mod tidy

api:
	go run ./cmd/api-service

notifier:
	go run ./cmd/notification-service