BINARY_NAME=go-api

ENV ?= development


run-dev:
	@echo "Running in $(ENV) mode..."
	APP_ENV=$(ENV) air

dev-build:
	@echo "Running in $(ENV) mode..."
	APP_ENV=$(ENV) go build -o ./build/$(BINARY_NAME) ./cmd/server/main.go

build:
	@echo "Running in production mode..."
	APP_ENV=production go build -o ./build/$(BINARY_NAME) ./cmd/server/main.go