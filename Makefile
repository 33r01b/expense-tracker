SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

DATABASE_DSN ?= postgres://app:app@postgres:5432/expense_tracker?sslmode=disable
TEST_DATABASE_DSN ?= postgres://test:test@postgres-test:5432/expense_tracker?sslmode=disable
MIGRATIONS_DIR ?= /migrations
DOCKER_COMPOSE ?= docker compose
SMOKE_BASE_URL ?= http://localhost:3000
SMOKE_API_LOG ?= /tmp/expense-tracker-smoke-api.log

.PHONY: help check-tools run lint up down test test-unit test-integration ci \
	migrate-create migrate-up migrate-down test-migrate-up test-migrate-down test-db-reset \
	test@migrate-up test@migrate-down check-smoke-tools smoke-prep smoke

help:
	@echo "Available targets:"
	@echo "  run                 - Run API locally"
	@echo "  lint                - Run golangci-lint"
	@echo "  test                - Run all tests with CONFIG_PATH=test.env"
	@echo "  test-unit           - Run unit tests"
	@echo "  test-integration    - Run integration tests"
	@echo "  up / down           - Start/stop docker services"
	@echo "  migrate-create      - Create migration (usage: make migrate-create name=add_table)"
	@echo "  migrate-up/down     - Apply or rollback one app migration"
	@echo "  test-migrate-up/down- Apply or rollback one test migration"
	@echo "  test-db-reset       - Rollback and re-apply test migrations"
	@echo "  ci                  - lint + test"
	@echo "  smoke               - One-command smoke flow (db up + migrations + api + smoke script)"

check-tools:
	@command -v go >/dev/null || (echo "go is not installed" && exit 1)
	@command -v golangci-lint >/dev/null || (echo "golangci-lint is not installed" && exit 1)
	@command -v docker >/dev/null || (echo "docker is not installed" && exit 1)

check-smoke-tools:
	@command -v curl >/dev/null || (echo "curl is not installed" && exit 1)
	@command -v jq >/dev/null || (echo "jq is not installed" && exit 1)

run:
	go run ./cmd/api

lint:
	golangci-lint run

up:
	$(DOCKER_COMPOSE) up -d

down:
	$(DOCKER_COMPOSE) down

migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=add_accounts_table" && exit 1)
	$(DOCKER_COMPOSE) run --rm migrate create -dir=$(MIGRATIONS_DIR) -ext sql -seq "$(name)"

migrate-up:
	$(DOCKER_COMPOSE) run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) up

migrate-down:
	$(DOCKER_COMPOSE) run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) down 1

test:
	CONFIG_PATH=test.env go test ./...

test-unit:
	CONFIG_PATH=test.env go test ./internal/usecase/... ./internal/security/...

test-integration:
	CONFIG_PATH=test.env go test ./internal/repository/postgres/...

test-migrate-up:
	$(DOCKER_COMPOSE) run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(TEST_DATABASE_DSN) up

test-migrate-down:
	$(DOCKER_COMPOSE) run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(TEST_DATABASE_DSN) down 1

test-db-reset: test-migrate-down test-migrate-up

ci: lint test

smoke-prep: up migrate-up

smoke: check-smoke-tools smoke-prep
	@set -euo pipefail; \
	tmp_api_bin=$$(mktemp /tmp/expense-tracker-smoke-api.XXXXXX); \
	cleanup() { \
		if [ -n "$${api_pid:-}" ] && kill -0 "$$api_pid" >/dev/null 2>&1; then \
			kill "$$api_pid" >/dev/null 2>&1 || true; \
			for i in $$(seq 1 20); do \
				if ! kill -0 "$$api_pid" >/dev/null 2>&1; then break; fi; \
				sleep 0.1; \
			done; \
			kill -9 "$$api_pid" >/dev/null 2>&1 || true; \
			wait "$$api_pid" >/dev/null 2>&1 || true; \
		fi; \
		rm -f "$$tmp_api_bin"; \
	}; \
	trap cleanup EXIT INT TERM; \
	CONFIG_PATH=.env go build -o "$$tmp_api_bin" ./cmd/api; \
	CONFIG_PATH=.env "$$tmp_api_bin" > "$(SMOKE_API_LOG)" 2>&1 & api_pid=$$!; \
	for i in $$(seq 1 30); do \
		if curl -fsS "$(SMOKE_BASE_URL)/monitor/health" >/dev/null 2>&1; then break; fi; \
		if [ $$i -eq 30 ]; then \
			echo "api did not become ready, see $(SMOKE_API_LOG)"; \
			exit 1; \
		fi; \
		sleep 1; \
	done; \
	BASE_URL="$(SMOKE_BASE_URL)" ./scripts/smoke.sh
