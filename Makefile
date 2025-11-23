.PHONY: help build up down logs test test-integration test-e2e clean dev status metrics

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
	@echo "  make test            - Run all available tests"
	@echo "  make test-integration - Run integration tests"
	@echo "  make test-e2e        - Run E2E tests"
	@echo ""
	@echo "Development:"
	@echo "  make dev             - Start services in foreground"
	@echo "  make clean           - Stop services and remove containers"
	@echo "  make status          - Check service health status"
	@echo "  make metrics         - View metrics"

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
	@echo "Running all available tests..."
	@bash run_tests.sh all

test-integration: up
	@echo "Running integration tests..."
	@bash run_tests.sh integration

test-e2e: up
	@echo "Running E2E tests..."
	@bash run_tests.sh e2e

# View metrics
metrics:
	@echo "Viewing metrics..."
	@bash view_metrics.sh

# Development targets
status:
	@echo "Service Status:"
	@curl -s http://localhost:8080/health > /dev/null && echo "✅ Service is running" || echo "❌ Service not running"

# Информация о доступных тестах
list-tests:
	@echo "Available test scripts:"
	@ls -la *.sh 2>/dev/null | grep -E '(test|e2e|integration|metrics)' || echo "No test scripts found"
	@echo ""
	@echo "Available test targets: test test-integration test-e2e"