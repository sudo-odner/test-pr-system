.PHONY: up down restart test loadtest cover seed lint

include .env
export

up:
	docker-compose up app postgres migrator -d --build

down:
	docker-compose down

restart: down up

test:
	go test -v ./...

loadtest:
	k6 run ./loadtest/*

cover:
	go test -coverpkg=./internal/... -coverprofile=coverage.out ./internal/... ./tests/...
	go tool cover -func=coverage.out

seed:
	docker-compose run --rm seed

lint:
	golangci-lint run ./...
