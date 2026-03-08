SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

DATABASE_DSN ?= postgres://app:app@postgres:5432/expense_tracker?sslmode=disable
TEST_DATABASE_DSN ?= postgres://test:test@postgres-test:5432/expense_tracker?sslmode=disable
MIGRATIONS_DIR ?= /migrations
DOCKER_COMPOSE ?= docker compose

.PHONY: help check-tools run lint up down test test-unit test-integration ci \
	migrate-create migrate-up migrate-down test-migrate-up test-migrate-down test-db-reset \
	test@migrate-up test@migrate-down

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

check-tools:
	@command -v go >/dev/null || (echo "go is not installed" && exit 1)
	@command -v golangci-lint >/dev/null || (echo "golangci-lint is not installed" && exit 1)
	@command -v docker >/dev/null || (echo "docker is not installed" && exit 1)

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
