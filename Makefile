# Go Starter Makefile

APP_NAME = go-starter
MAIN     = ./cmd/main.go

## run: run the app
run:
	go run $(MAIN)

## build: build binary
build:
	go build -o bin/$(APP_NAME) $(MAIN)

## test: run tests
test:
	go test -race -cover ./...

## lint: run linter
lint:
	golangci-lint run ./...

## tidy: tidy modules
tidy:
	go mod tidy

## docker-build: build docker image
docker-build:
	docker build -t $(APP_NAME):latest .

## docker-run: run docker container
docker-run:
	docker run -p 8080:8080 --env-file .env $(APP_NAME):latest

## migrate-up: run DB migrations
migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

## migrate-down: rollback DB migrations
migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

## help: show this help
help:
	@grep -E '^## ' Makefile | sed 's/## //'

.PHONY: run build test lint tidy docker-build docker-run help
