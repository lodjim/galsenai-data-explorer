.PHONY: help run build test lint fmt vet tidy docker-build \
	tools migrate-up migrate-down migrate-reset migrate-status seed sqlc

APP := galsenai-data-explorer-api
BIN_DIR := bin
TOOLS_DIR := $(BIN_DIR)/tools
GOOSE ?= $(TOOLS_DIR)/goose
SQLC ?= $(TOOLS_DIR)/sqlc
GOOSE_VERSION ?= v3.30.2
SQLC_VERSION ?= v1.31.1
DATABASE_URL ?= postgres://galsenai:galsenai@localhost:5432/galsenai?sslmode=disable
MIGRATIONS_DIR := migrations
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)
DOCKER_IMAGE ?= galsenai-data-explorer-api:$(VERSION)

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "}; /^[a-zA-Z0-9_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the API locally (development defaults; override env vars as needed)
	go run -ldflags "$(LDFLAGS)" ./cmd/api

build: ## Build the API binary into bin/
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP) ./cmd/api

test: ## Run unit tests with the race detector
	go test -race -count=1 ./...

lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format Go sources
	gofmt -s -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go.mod and go.sum
	go mod tidy

tools: ## Install pinned goose and sqlc binaries into bin/tools
	@mkdir -p $(TOOLS_DIR)
	GOBIN="$(CURDIR)/$(TOOLS_DIR)" go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	GOBIN="$(CURDIR)/$(TOOLS_DIR)" go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

migrate-up: ## Apply all pending goose migrations (override DATABASE_URL as needed)
	@test -x "$(GOOSE)" || { echo "goose not found at $(GOOSE). Run 'make tools' or set GOOSE=/path/to/goose."; exit 1; }
	"$(GOOSE)" -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down: ## Roll back the most recent goose migration
	@test -x "$(GOOSE)" || { echo "goose not found at $(GOOSE). Run 'make tools' or set GOOSE=/path/to/goose."; exit 1; }
	"$(GOOSE)" -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-reset: ## Roll back all goose migrations
	@test -x "$(GOOSE)" || { echo "goose not found at $(GOOSE). Run 'make tools' or set GOOSE=/path/to/goose."; exit 1; }
	"$(GOOSE)" -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down-to 0

migrate-status: ## Show applied and pending goose migrations
	@test -x "$(GOOSE)" || { echo "goose not found at $(GOOSE). Run 'make tools' or set GOOSE=/path/to/goose."; exit 1; }
	"$(GOOSE)" -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

seed: ## Load deterministic sample data into the migrated database
	psql "$(DATABASE_URL)" -v ON_ERROR_STOP=1 -f db/seed.sql

sqlc: ## Regenerate typed Go query code from db/queries and migrations
	@test -x "$(SQLC)" || { echo "sqlc not found at $(SQLC). Run 'make tools' or set SQLC=/path/to/sqlc."; exit 1; }
	"$(SQLC)" generate

docker-build: ## Build the multi-stage API container image
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) -t $(DOCKER_IMAGE) .
