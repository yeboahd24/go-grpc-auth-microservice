# Makefile for Go gRPC Authentication Platform

.PHONY: help build run-docker run-local clean test proto

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build Docker images
	@echo "Building Docker images..."
	cd docker && docker compose build

run-docker: ## Run all services with Docker Compose
	@echo "Starting all services with Docker Compose..."
	cd docker && docker compose up -d
	@echo "Services started. Check status with: make status"

run-local: ## Run services locally (requires PostgreSQL and Redis running)
	@echo "Starting services locally..."
	@echo "Make sure PostgreSQL and Redis are running first!"
	@echo "Starting notification service..."
	cd notification-service && go run cmd/main.go &
	@echo "Starting auth service..."
	cd auth-service && go run cmd/main.go &

stop: ## Stop all Docker services
	@echo "Stopping all services..."
	cd docker && docker compose down

status: ## Check service status
	@echo "Checking service status..."
	cd docker && docker compose ps

logs: ## Show logs from all services
	cd docker && docker compose logs -f

logs-auth: ## Show auth service logs
	cd docker && docker compose logs -f auth-service

logs-notification: ## Show notification service logs
	cd docker && docker compose logs -f notification-service

clean: ## Clean up Docker containers and images
	@echo "Cleaning up..."
	cd docker && docker compose down -v --rmi all
test: ## Run basic connectivity tests
	@echo "Checking service status..."
	cd docker && docker compose ps
	@echo ""
	@echo "Test the API with:"
	@echo "  make test-register"
	@echo "  make test-login"

deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	cd auth-service && go mod tidy
	cd notification-service && go mod tidy

proto: ## Generate protobuf files (requires protoc)
	@echo "Generating protobuf files..."
	cd auth-service && make proto
	cd notification-service && make proto

dev-setup: ## Setup development environment
	@echo "Setting up development environment..."
	@echo "Installing grpcurl for testing..."
	go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	make deps

# Example API calls
test-register: ## Test user registration
	grpcurl -plaintext -d '{"email": "test@example.com", "password": "password123"}' localhost:50051 auth.AuthService/Register

test-login: ## Test user login
	grpcurl -plaintext -d '{"email": "test@example.com", "password": "password123"}' localhost:50051 auth.AuthService/Login

# Database operations
db-reset: ## Reset database (WARNING: destroys all data)
	@echo "Resetting database..."
	cd docker && docker-compose down -v
	cd docker && docker-compose up -d postgres redis
	@echo "Waiting for database to be ready..."
	sleep 10
	cd docker && docker-compose up -d auth-service notification-service