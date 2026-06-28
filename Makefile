DATABASE_URL ?= postgres://canary:canary@localhost:5432/canary?sslmode=disable
BINARY = bin/canary

.PHONY: build run test dev docker-up docker-down migrate-up migrate-down migrate-reset

## Build
build:
	go build -o $(BINARY) ./cmd/canary

## Run all tests
test:
	go test ./...

test-v:
	go test -v ./...

## Docker
docker-up:
	docker-compose up -d db

docker-down:
	docker-compose down

## Migrations (run independently, not on server start)
migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

migrate-reset:
	migrate -path db/migrations -database "$(DATABASE_URL)" drop -f
	migrate -path db/migrations -database "$(DATABASE_URL)" up

## Dev: start DB → migrate → run server
dev: docker-up migrate-up
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/canary
