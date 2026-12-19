# GalsenAI Data Explorer — root task runner. Run `make help` for all targets.
# The Docker stack needs only Docker; host targets need Go and Node.js too.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

# Optional local overrides for ports and credentials (see .env.example).
-include .env

COMPOSE ?= docker compose
POSTGRES_USER ?= galsenai
POSTGRES_PASSWORD ?= galsenai
POSTGRES_DB ?= galsenai
POSTGRES_PORT ?= 5432
API_PORT ?= 8080
FRONTEND_PORT ?= 5173
MAILPIT_UI_PORT ?= 8025
TEST_DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/postgres?sslmode=disable

export API_PORT FRONTEND_PORT

BACKEND := $(MAKE) --no-print-directory -C backend
NPM := npm --prefix frontend

.PHONY: help setup install dev up down reset logs ps migrate migrate-status seed psql \
	test test-backend test-integration test-frontend coverage lint lint-backend lint-frontend \
	fmt build docker-build e2e ci clean

help: ## Show this help
	@printf 'Usage: make <target>\n\n'
	@awk 'BEGIN {FS = ":.*## "}; /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-17s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@printf '\nHost ports come from .env (API_PORT=%s, FRONTEND_PORT=%s, POSTGRES_PORT=%s).\n' "$(API_PORT)" "$(FRONTEND_PORT)" "$(POSTGRES_PORT)"

## ---- Setup -------------------------------------------------------------------

setup: ## Create local .env files from the examples (never overwrites)
	@for f in .env backend/.env frontend/.env; do \
		if [[ -f "$$f" ]]; then echo "$$f exists, keeping it"; else cp "$$f.example" "$$f" && echo "created $$f"; fi; \
	done

install: ## Install host dependencies (Go modules, npm packages, goose/sqlc)
	cd backend && go mod download
	$(BACKEND) tools
	$(NPM) ci

## ---- Docker stack ------------------------------------------------------------

dev: ## Start the full stack in Docker (Postgres, migrations, API, worker, SPA, Mailpit)
	$(COMPOSE) --profile frontend up --build -d
	@printf '\n  App:      http://localhost:%s\n  API:      http://localhost:%s/healthz\n  Mailpit:  http://localhost:%s\n\n' "$(FRONTEND_PORT)" "$(API_PORT)" "$(MAILPIT_UI_PORT)"
	@echo "Seed sample data with 'make seed'; follow logs with 'make logs'."

up: ## Start the backend stack in Docker without the SPA (run `npm run dev` on the host)
	$(COMPOSE) up --build -d
	@printf '\n  API:      http://localhost:%s/healthz\n  Mailpit:  http://localhost:%s\n\n' "$(API_PORT)" "$(MAILPIT_UI_PORT)"

down: ## Stop the stack (keeps the database volume)
	$(COMPOSE) --profile frontend down

reset: ## Stop the stack and delete its volumes (database, node_modules, npm cache)
	$(COMPOSE) --profile frontend down -v

logs: ## Follow logs (SERVICE=api to filter)
	$(COMPOSE) --profile frontend logs -f --tail=100 $(SERVICE)

ps: ## Show stack status
	$(COMPOSE) --profile frontend ps

## ---- Database ----------------------------------------------------------------

migrate: ## Apply pending migrations to the Compose database
	$(COMPOSE) up -d --wait postgres
	$(COMPOSE) run --rm --build migrate up

migrate-status: ## Show migration status of the Compose database
	$(COMPOSE) run --rm migrate status

seed: migrate ## Migrate, then load deterministic sample data (idempotent)
	$(COMPOSE) exec -T postgres psql -v ON_ERROR_STOP=1 -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)" < backend/db/seed.sql

psql: ## Open a psql shell in the Compose database
	$(COMPOSE) exec postgres psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)"

## ---- Quality -----------------------------------------------------------------

test: test-backend test-frontend ## Run backend and frontend unit tests

test-backend: ## Go tests with -race (Postgres tests skip without TEST_DATABASE_URL)
	$(BACKEND) test

test-integration: ## Go tests including Postgres integration tests (starts Compose Postgres)
	$(COMPOSE) up -d --wait postgres
	$(BACKEND) test-integration TEST_DATABASE_URL="$(TEST_DATABASE_URL)"

test-frontend: ## Vitest unit and component tests
	$(NPM) test

coverage: ## Go and Vitest coverage reports
	cd backend && go test -count=1 -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1
	$(NPM) run test:coverage

lint: lint-backend lint-frontend ## Run all linters and type checks

lint-backend: ## golangci-lint and sqlc drift check
	$(BACKEND) lint
	$(BACKEND) sqlc-check

lint-frontend: ## ESLint, TypeScript, Prettier, and OpenAPI validation
	$(NPM) run lint
	$(NPM) run typecheck
	$(NPM) run format:check
	$(NPM) run api:validate

fmt: ## Format Go and frontend sources
	$(BACKEND) fmt
	$(NPM) run format

## ---- Build -------------------------------------------------------------------

build: ## Build Go binaries (backend/bin) and the production SPA (frontend/dist)
	$(BACKEND) build
	$(NPM) run build

docker-build: ## Build the api, worker, and migrate images
	$(BACKEND) docker-build

## ---- End to end --------------------------------------------------------------

e2e: ## Smoke-test the running stack (start it with `make dev` or `make up` first)
	./scripts/smoke.sh

ci: lint test-integration test-frontend build docker-build ## Run the CI checks locally

clean: ## Remove build outputs and coverage reports
	rm -rf backend/bin/galsenai-data-explorer-* backend/coverage.out frontend/dist frontend/coverage
