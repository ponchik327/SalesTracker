.PHONY: help install lint up down down-volumes logs test-unit test-integration mocks build

BIN_DIR := $(CURDIR)/bin
GOLANGCI_VERSION := v1.64.8
MOCKERY_VERSION := v2.53.3
SERVICE := salestracker

help: ## Show this help
	@awk 'BEGIN{FS=":.*##"; printf "Targets:\n"} /^[a-zA-Z_-]+:.*##/ {printf "  %-22s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dev dependencies (golangci-lint, mockery) into ./bin
	@mkdir -p $(BIN_DIR)
	GOBIN=$(BIN_DIR) go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_VERSION)
	GOBIN=$(BIN_DIR) go install github.com/vektra/mockery/v2@$(MOCKERY_VERSION)

lint: ## Run golangci-lint locally
	$(BIN_DIR)/golangci-lint run ./...

mocks: ## Regenerate mocks via mockery
	$(BIN_DIR)/mockery

up: ## Bring up all containers via docker compose
	docker compose up -d --build

down: ## Stop all containers (keep volumes)
	docker compose down

down-volumes: ## Stop all containers and remove volumes
	docker compose down -v

logs: ## Tail service logs
	docker compose logs -f $(SERVICE)

test-unit: ## Run unit tests
	go test -race -count=1 ./internal/...

test-integration: ## Run integration tests (requires Docker)
	go test -race -count=1 -tags=integration ./tests/integration/...

build: ## Build service binary
	CGO_ENABLED=0 go build -o $(BIN_DIR)/$(SERVICE) ./cmd/salestracker
