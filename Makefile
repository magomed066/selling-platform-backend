include .env

.PHONY: build run

MIGRATION_PATH = ./cmd/migrate/migrations
MIGRATION_NAME = $(word 2,$(MAKECMDGOALS))

DATABASE_URL = $(patsubst "%",%,$(patsubst '%',%,$(DB_ADDR)))

MIGRATE = migrate -path="$(MIGRATION_PATH)" -database="$(DATABASE_URL)"

steps ?= 1

build:
	@go build -o bin/main cmd/api/*.go

run: build
	@./bin/main

dev: 
	@air

create-migration: 
	@migrate create -ext sql -dir "${MIGRATION_PATH}" -seq "${MIGRATION_NAME}"

migrate-up:
	@$(MIGRATE) up

migrate-down:
	@$(MIGRATE) down $(steps)

.PHONY: seed
seed:
	@go run ./cmd/migrate/seed