.PHONY: help build run test clean docker-up docker-down fmt lint migrate

help:
	@echo "Argho - Inventory Management System"
	@echo ""
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"
	@echo "  make docker-logs    - View Docker logs"
	@echo "  make migrate        - Run database migrations"
	@echo "  make dev            - Run with hot reload (requires air)"
	@echo ""

build:
	@echo "Building application..."
	@CGO_ENABLED=1 go build -o bin/server ./cmd/server
	@echo "Build complete: bin/server"

run: build
	@echo "Starting application..."
	@./bin/server

test:
	@echo "Running tests..."
	@go test -v -race ./...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean:
	@echo "Cleaning..."
	@rm -f bin/server
	@rm -f coverage.out coverage.html
	@go clean

fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete"

lint:
	@echo "Running linter..."
	@golangci-lint run ./... --timeout=5m

docker-up:
	@echo "Starting Docker containers..."
	@docker-compose up -d
	@echo "Containers started. Waiting for database to be ready..."
	@sleep 5
	@echo "Database is ready!"

docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose down

docker-logs:
	@docker-compose logs -f app

migrate:
	@echo "Running database migrations..."
	@psql $(DATABASE_URL) < migrations/001_init_schema.sql
	@echo "Migrations complete"

dev:
	@echo "Starting development server with hot reload..."
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	@air

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded"

install-tools:
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/cosmtrek/air@latest
	@echo "Tools installed"

# Database commands
db-create:
	@echo "Creating database..."
	@createdb argho || true

db-drop:
	@echo "Dropping database..."
	@dropdb argho || true

db-reset: db-drop db-create migrate
	@echo "Database reset complete"

version:
	@go version

.DEFAULT_GOAL := help
