.PHONY: migrate-up migrate-down migrate-force migrate-version migrate-create
include .env


PG_USER ?= db_booking_room_user
PG_PASSWORD ?= db_booking_room_secret
PG_HOST ?= localhost
PG_PORT ?= 5432
PG_DB_NAME ?= db_booking_room
PG_SSLMODE ?= disable

DSN=postgres://$(PG_USER):$(PG_PASSWORD)@$(PG_HOST):$(PG_PORT)/$(PG_DB_NAME)?$(PG_SSLMODE)
MIGRATION_PATH=./migrations

migrate-up:
	migrate -path $(MIGRATION_PATH) -database "$(DSN)" up

migrate-down:
	migrate -path $(MIGRATION_PATH) -database "$(DSN)" down

migrate-force:
	migrate -path $(MIGRATION_PATH) -database "$(DSN)" force $(force)

migrate-version:
	migrate -path $(MIGRATION_PATH) -database "$(DSN)" version

migrate-create:
	migrate create -ext sql -dir $(MIGRATION_PATH) -seq=false $(name)
