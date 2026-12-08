# King's Blog — developer commands. Run `make help` for the list.
#
# Requirements: Docker, Go (see backend/go.mod), Node >= 22.23.4 + pnpm 12, GNU make.
# On Windows, recipes run in Git Bash (detected below); override with `make SHELL=...`.

ifeq ($(OS),Windows_NT)
SHELL := $(firstword $(wildcard C:/PROGRA~1/Git/bin/bash.exe C:/PROGRA~2/Git/bin/bash.exe) bash)
DOCKER_USER :=
else
SHELL := bash
DOCKER_USER := --user $(shell id -u):$(shell id -g)
endif
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

# Stop Git Bash from rewriting container paths like /src into C:/Program Files/Git/src.
export MSYS_NO_PATHCONV := 1

# -race needs cgo (gcc); CI enables it with GO_TEST_FLAGS="-race -count=1".
GO_TEST_FLAGS ?= -count=1

SQLC_VERSION     := 1.31.1
GOLANGCI_VERSION := v2.15.0

COMPOSE_DEV := docker compose -f deploy/docker-compose.dev.yml

# Tool runners (overridable, e.g. CI uses natively installed binaries: `make SQLC=sqlc`).
SQLC     ?= docker run --rm $(DOCKER_USER) -v "$(CURDIR)/backend:/src" -w /src sqlc/sqlc:$(SQLC_VERSION)
GOLANGCI ?= docker run --rm -v "$(CURDIR)/backend:/app" -v kb-golangci-cache:/root/.cache -w /app golangci/golangci-lint:$(GOLANGCI_VERSION) golangci-lint

# Paths produced by `make gen`; CI fails if regenerating changes them.
GENERATED := backend/internal/oapi backend/internal/platform/db/platformdb web/src/lib/api/schema.d.ts

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------- dev

.PHONY: dev dev-down dev-logs dev-reset
dev: ## Start the full stack with hot reload on http://localhost:8080
	$(COMPOSE_DEV) up --build

dev-down: ## Stop the dev stack (keeps the database volume)
	$(COMPOSE_DEV) down

dev-logs: ## Follow logs of the dev stack
	$(COMPOSE_DEV) logs -f

dev-reset: ## Stop the dev stack and DELETE its volumes (database included)
	$(COMPOSE_DEV) down -v

# ---------------------------------------------------------------------------- codegen

.PHONY: gen gen-go gen-sql gen-ts check-gen
gen: gen-go gen-sql gen-ts ## Regenerate all code from api/openapi.yaml and SQL queries

gen-go: ## Go server interface from OpenAPI (oapi-codegen)
	cd backend && go tool oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml

gen-sql: ## Go query code from db/queries (sqlc)
	$(SQLC) generate

gen-ts: ## TypeScript types from OpenAPI (openapi-typescript)
	cd web && pnpm run --silent gen:api

check-gen: gen ## Fail if generated code is out of date
	@changed="$$(git diff --name-only -- $(GENERATED); git ls-files --others --exclude-standard -- $(GENERATED))"; \
	if [ -n "$$changed" ]; then \
		echo "Generated code is out of date. Run 'make gen' and commit the result:"; \
		echo "$$changed"; git --no-pager diff --stat -- $(GENERATED); exit 1; \
	fi
	@echo "Generated code is up to date."

# ---------------------------------------------------------------------------- quality

.PHONY: lint lint-go lint-web fmt
lint: lint-go lint-web ## Lint backend and web

lint-go: ## golangci-lint (incl. gofmt/goimports)
	cd backend && $(GOLANGCI) run ./...

lint-web: ## ESLint + Prettier check + astro check (types)
	cd web && pnpm lint && pnpm format:check && pnpm check

fmt: ## Format Go and web sources
	cd backend && $(GOLANGCI) fmt ./...
	cd web && pnpm format

.PHONY: test test-go test-go-short test-web
test: test-go test-web ## Run all tests (Go integration tests need Docker)

test-go: ## Go unit + integration tests (testcontainers)
	cd backend && go test $(GO_TEST_FLAGS) ./...

test-go-short: ## Go unit tests only (no Docker)
	cd backend && go test -short ./...

test-web: build-web ## Web e2e tests (Playwright) against the production build
	cd web && pnpm test:e2e

# ---------------------------------------------------------------------------- build

.PHONY: build build-go build-web docker-build docker-smoke
build: build-go build-web ## Build backend binary and web bundle

build-go: ## Build the Go binary into backend/bin/api
	cd backend && CGO_ENABLED=0 go build -trimpath -o bin/api ./cmd/api

build-web: ## Build the Astro server bundle into web/dist
	cd web && pnpm build

docker-build: ## Build production images (runtime targets)
	docker build --target runtime -t kings-blog-api:local backend
	docker build --target runtime -t kings-blog-web:local web

docker-smoke: ## Start the web runtime image and probe key routes (run docker-build first)
	bash deploy/smoke-web.sh kings-blog-web:local

# ---------------------------------------------------------------------------- database

.PHONY: migrate-up migrate-down migrate-status migrate-create
migrate-up: ## Apply pending migrations (dev stack must be running)
	$(COMPOSE_DEV) exec api go run ./cmd/api migrate up

migrate-down: ## Roll back the last migration (dev stack must be running)
	$(COMPOSE_DEV) exec api go run ./cmd/api migrate down

migrate-status: ## Show migration status (dev stack must be running)
	$(COMPOSE_DEV) exec api go run ./cmd/api migrate status

migrate-create: ## Create a migration: make migrate-create name=blog_init
	@test -n "$(name)" || { echo "usage: make migrate-create name=<module>_<description>"; exit 1; }
	cd backend && go run ./cmd/api migrate create $(name)
