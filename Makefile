.PHONY: help build up down logs test test-curl test-integration test-e2e test-load test-stress lint fmt clean dev

# Default target
help:
	@echo "PR Review Service - Makefile Commands"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make up              - Start services with docker-compose"
	@echo "  make down            - Stop services"
	@echo "  make logs            - Show service logs"
	@echo "  make build           - Build Docker image"
	@echo ""
	@echo "Test Commands:"
	@echo "  make test            - Run all tests"
	@echo "  make test-curl       - Run CURL/HTTP endpoint tests"
	@echo "  make test-integration - Run integration tests"
	@echo "  make test-e2e        - Run E2E tests"
	@echo "  make test-load       - Run load tests (Apache Bench)"
	@echo "  make test-stress     - Run stress tests (K6)"
	@echo ""
	@echo "Code Quality:"
	@echo "  make lint            - Run Go linter (golangci-lint)"
	@echo "  make fmt             - Format code (gofmt)"
	@echo ""
	@echo "Development:"
	@echo "  make dev             - Start services in foreground"
	@echo "  make clean           - Stop services and remove containers"

# Docker targets
up:
	docker-compose up -d
	@echo "Services started. App available at http://localhost:8080"

down:
	docker-compose down

logs:
	docker-compose logs -f

build:
	docker-compose build

dev:
	docker-compose up

clean:
	docker-compose down -v

# Test targets
test: up
	@echo "Running all tests..."
	@bash run_tests.sh all

test-curl: up
	@echo "Running CURL tests..."
	@bash run_tests.sh curl

test-integration: up
	@echo "Running integration tests..."
	@bash run_tests.sh integration

test-e2e: up
	@echo "Running E2E tests..."
	@bash run_tests.sh e2e

test-load: up
	@echo "Running load tests..."
	@bash run_tests.sh load

test-stress: up
	@echo "Running stress tests (requires K6)..."
	@bash run_tests.sh stress

# Code quality targets
lint:
	@echo "Running linter..."
	golangci-lint run ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...

# Development targets
verify-setup:
	@echo "Verifying project setup..."
	@bash verify_project.sh

status:
	@echo "Service Status:"
	@curl -s http://localhost:8080/health && echo "" || echo "Service not running"
