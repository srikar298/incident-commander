# ============================================
# Incident Commander — Makefile
# ============================================
# Usage: make <target>
#
# Targets:
#   make dev        — Start all services (Docker) + run server with hot reload
#   make build      — Build Go binary
#   make test       — Run all tests
#   make lint       — Run linter
#   make migrate-up — Run database migrations
#   make help       — Show this help

.PHONY: help build run dev test lint clean docker-up docker-down migrate-up migrate-down seed

# ── Variables ──
BINARY_NAME=incident-commander
GO=go
GOFLAGS=-v
DOCKER_COMPOSE=docker compose
MIGRATE=migrate

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

## help: Show this help message
help:
	@echo "$(GREEN)Incident Commander$(NC) — Available Commands:"
	@echo ""
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':' | sed 's/^/  /'
	@echo ""

# ═══════════════════════════════════════════
#  Development
# ═══════════════════════════════════════════

## dev: Start infrastructure (Postgres, Redis) and run server with hot reload
dev: docker-up
	@echo "$(GREEN)Starting server with hot reload...$(NC)"
	@which air > /dev/null 2>&1 || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	air

## run: Run the server directly (no hot reload)
run:
	$(GO) run $(GOFLAGS) ./cmd/server/main.go

## build: Build the Go binary
build:
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	CGO_ENABLED=0 $(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) ./cmd/server/main.go
	@echo "$(GREEN)Binary built: bin/$(BINARY_NAME)$(NC)"

## clean: Remove build artifacts
clean:
	@echo "$(YELLOW)Cleaning...$(NC)"
	rm -rf bin/
	rm -rf tmp/
	$(GO) clean

# ═══════════════════════════════════════════
#  Docker
# ═══════════════════════════════════════════

## docker-up: Start PostgreSQL, Redis via Docker Compose
docker-up:
	@echo "$(GREEN)Starting infrastructure...$(NC)"
	$(DOCKER_COMPOSE) up -d postgres redis
	@echo "$(GREEN)Waiting for PostgreSQL to be ready...$(NC)"
	@sleep 3
	@echo "$(GREEN)Infrastructure ready!$(NC)"

## docker-down: Stop all Docker containers
docker-down:
	@echo "$(YELLOW)Stopping infrastructure...$(NC)"
	$(DOCKER_COMPOSE) down

## docker-build: Build all Docker images
docker-build:
	$(DOCKER_COMPOSE) build

## docker-all: Start everything in Docker (server + infra)
docker-all:
	$(DOCKER_COMPOSE) up --build

## docker-clean: Stop containers and remove volumes
docker-clean:
	$(DOCKER_COMPOSE) down -v --remove-orphans

# ═══════════════════════════════════════════
#  Database
# ═══════════════════════════════════════════

## migrate-up: Run all pending database migrations
migrate-up:
	@echo "$(GREEN)Running migrations...$(NC)"
	$(MIGRATE) -path migrations -database "postgres://incident_commander:localdev_password_change_me@localhost:5432/incident_commander?sslmode=disable" up
	@echo "$(GREEN)Migrations complete!$(NC)"

## migrate-down: Rollback last database migration
migrate-down:
	@echo "$(YELLOW)Rolling back last migration...$(NC)"
	$(MIGRATE) -path migrations -database "postgres://incident_commander:localdev_password_change_me@localhost:5432/incident_commander?sslmode=disable" down 1

## migrate-create: Create a new migration (usage: make migrate-create name=create_users)
migrate-create:
	@echo "$(GREEN)Creating migration: $(name)$(NC)"
	$(MIGRATE) create -ext sql -dir migrations -seq $(name)

## seed: Seed database with test data
seed:
	$(GO) run ./scripts/seed/main.go

# ═══════════════════════════════════════════
#  Testing
# ═══════════════════════════════════════════

## test: Run all tests
test:
	@echo "$(GREEN)Running tests...$(NC)"
	$(GO) test ./... -v -count=1

## test-short: Run tests (skip integration tests)
test-short:
	$(GO) test ./... -v -short -count=1

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "$(GREEN)Running tests with coverage...$(NC)"
	$(GO) test ./... -v -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report: coverage.html$(NC)"

## test-race: Run tests with race condition detection
test-race:
	@echo "$(GREEN)Running tests with race detector...$(NC)"
	$(GO) test ./... -v -race -count=1

## test-integration: Run integration tests only
test-integration: docker-up
	$(GO) test ./... -v -run Integration -count=1

# ═══════════════════════════════════════════
#  Code Quality
# ═══════════════════════════════════════════

## lint: Run golangci-lint
lint:
	@echo "$(GREEN)Running linter...$(NC)"
	@which golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

## fmt: Format all Go files
fmt:
	$(GO) fmt ./...
	goimports -w .

## vet: Run go vet
vet:
	$(GO) vet ./...

## check: Run all code quality checks
check: fmt vet lint test
	@echo "$(GREEN)All checks passed!$(NC)"

# ═══════════════════════════════════════════
#  Frontend
# ═══════════════════════════════════════════

## web-install: Install frontend dependencies
web-install:
	cd web && pnpm install

## web-dev: Start frontend dev server
web-dev:
	cd web && pnpm dev

## web-build: Build frontend for production
web-build:
	cd web && pnpm build

## web-lint: Lint frontend code
web-lint:
	cd web && pnpm lint