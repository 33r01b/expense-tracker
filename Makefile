DATABASE_DSN=postgres://app:app@postgres:5432/expense_tracker?sslmode=disable
MIGRATIONS_DIR=/migrations

run:
	go run ./cmd/api

lint:
	golangci-lint run

up:
	docker-compose up -d

down:
	docker-compose down

migrate-create:
	docker-compose run --rm migrate create -dir=$(MIGRATIONS_DIR) -ext sql -seq migration

migrate-up:
	docker-compose run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) up

migrate-down:
	docker-compose run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) down 1

test:
	CONFIG_PATH=test.env go test ./...

test@migrate-up:
	docker-compose run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) up

test@migrate-down:
	docker-compose run --rm migrate -path=$(MIGRATIONS_DIR) -database=$(DATABASE_DSN) down 1
