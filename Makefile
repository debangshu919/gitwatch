ifeq ($(OS),Windows_NT)
SHELL := C:/Program Files/Git/bin/bash.exe
.SHELLFLAGS := -c
endif

.DEFAULT_GOAL := help
.PHONY: help install dev-infra dev-poller dev-notifier dev-api dev-web dev-auth \
        build build-go build-web test test-go lint fmt tidy up up-prod down logs clean

GO_PKGS  := ./services/... ./internal/...
COMPOSE  := docker compose --project-directory . -f deploy/compose.yml
COMPOSE_PROD := $(COMPOSE) -f deploy/compose.prod.yml
BIN_DIR  := bin
SERVICES := api poller notifier

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

install: ## Install Go and TS dependencies
	go mod download
	bun install

# --- local dev (run each in its own terminal) ---
dev-infra: ## Start Postgres + Kafka and create topics
	$(COMPOSE) up -d postgres kafka kafka-init

dev-poller: ## Run the poller
	go run ./services/poller

dev-notifier: ## Run the notifier
	go run ./services/notifier

dev-api: ## Run the API
	go run ./services/api

dev-web: ## Run the dashboard
	bun run --filter '@gitwatch/web' dev

dev-auth: ## Run the auth service
	bun run --filter '@gitwatch/auth' dev

# --- build ---
build: build-go build-web ## Build everything

build-go: ## Build Go binaries into ./bin
	@mkdir -p $(BIN_DIR)
	@for s in $(SERVICES); do \
		echo "building $$s"; \
		go build -o $(BIN_DIR)/$$s ./services/$$s || exit 1; \
	done

build-web: ## Build TS apps
	bun run --filter '*' build

# --- quality ---
test: test-go ## Run tests

test-go: ## Go tests with race detector
	go test -race $(GO_PKGS)

lint: ## Lint Go (needs golangci-lint)
	golangci-lint run $(GO_PKGS)

fmt: ## Format Go code
	gofmt -s -w services internal

tidy: ## Tidy go.mod
	go mod tidy

# --- docker ---
up: ## Start the full local stack
	$(COMPOSE) --profile app up -d --build

up-prod: ## Start the stack with production secret checks
	$(COMPOSE_PROD) --profile app up -d --build

down: ## Stop the stack
	$(COMPOSE) --profile app down

logs: ## Tail stack logs
	$(COMPOSE) --profile app logs -f

clean: ## Remove build output
	rm -rf $(BIN_DIR)
