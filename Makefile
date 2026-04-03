.PHONY: tidy build up down

## Download dependencies for both services
tidy:
	cd order-service && go mod tidy
	cd payment-service && go mod tidy

## Build both services locally
build:
	cd order-service && go build ./cmd/order-service
	cd payment-service && go build ./cmd/payment-service

## Start everything with Docker Compose
up:
	docker-compose up --build

## Stop everything
down:
	docker-compose down -v

## Run locally (requires PostgreSQL running)
run-payment:
	cd payment-service && go run ./cmd/payment-service

run-order:
	cd order-service && PAYMENT_SERVICE_URL=http://localhost:8081 go run ./cmd/order-service

## Apply migrations manually
migrate-orders:
	psql -U postgres -d orders_db -f order-service/migrations/001_init.sql

migrate-payments:
	psql -U postgres -d payments_db -f payment-service/migrations/001_init.sql
