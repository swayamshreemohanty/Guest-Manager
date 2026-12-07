SHELL := /bin/bash
GOBIN ?= $(shell go env GOPATH)/bin
DEV_DB_URL ?= postgres://guests:guests@localhost:5432/guests?sslmode=disable

.PHONY: help tools api web sqlc swagger build test lint migrate-up migrate-down migrate-version up down logs

help: ## Show targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-16s %s\n",$$1,$$2}'

tools: ## Install sqlc and swag
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/swaggo/swag/cmd/swag@latest

api: ## Run the Go API locally
	cd backend && DATABASE_URL=$(DEV_DB_URL) ADMIN_EMAIL=$${ADMIN_EMAIL:-admin@example.com} ADMIN_PASSWORD=$${ADMIN_PASSWORD:-change-me-please} go run ./cmd/server

web: ## Run the Vite dev server
	cd frontend && npm run dev

sqlc: ## Regenerate sqlc code
	cd backend && $(GOBIN)/sqlc generate

swagger: ## Regenerate the Swagger spec
	cd backend && $(GOBIN)/swag init -g cmd/server/main.go -o docs/swagger --parseInternal --outputTypes go,json,yaml

build: ## Build backend and frontend
	cd backend && go build ./...
	cd frontend && npm run build

test: ## Run all tests
	cd backend && go test ./...
	cd frontend && npm test

lint: ## Lint backend and frontend
	cd backend && go vet ./...
	cd frontend && npm run lint

migrate-up: ## Apply all migrations to the dev DB
	cd backend && DATABASE_URL=$(DEV_DB_URL) go run ./cmd/server migrate up

migrate-down: ## Roll back one migration on the dev DB
	cd backend && DATABASE_URL=$(DEV_DB_URL) go run ./cmd/server migrate down 1

migrate-version: ## Show schema version of the dev DB
	cd backend && DATABASE_URL=$(DEV_DB_URL) go run ./cmd/server migrate version

up: ## Full stack with bundled Postgres
	COMPOSE_PROFILES=bundled docker compose up -d --build

down: ## Stop the stack
	COMPOSE_PROFILES=bundled docker compose down

logs: ## Follow logs
	docker compose logs -f --tail=100
