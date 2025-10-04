# WanoFans API Makefile

.PHONY: help build run test clean docker-build docker-run

# Variables
BINARY_NAME=wanofans-api
DOCKER_IMAGE=wanofans/api
VERSION=1.0.0

help: ## Affiche l'aide
	@echo "Commandes disponibles:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

install: ## Installe les dépendances
	go mod download
	go mod tidy

build: ## Compile tous les services
	@echo "Building API Gateway..."
	go build -o bin/api-gateway ./cmd/api-gateway
	@echo "Building User Service..."
	go build -o bin/user-service ./cmd/user-service
	@echo "Building Payment Service..."
	go build -o bin/payment-service ./cmd/payment-service
	@echo "Building Content Service..."
	go build -o bin/content-service ./cmd/content-service
	@echo "Building Notification Service..."
	go build -o bin/notification-service ./cmd/notification-service

run-gateway: ## Lance l'API Gateway
	go run ./cmd/api-gateway

run-user: ## Lance le User Service
	go run ./cmd/user-service

run-payment: ## Lance le Payment Service
	go run ./cmd/payment-service

run-content: ## Lance le Content Service
	go run ./cmd/content-service

run-notification: ## Lance le Notification Service
	go run ./cmd/notification-service

test: ## Lance les tests
	go test -v ./...

test-coverage: ## Lance les tests avec couverture
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

clean: ## Nettoie les fichiers de build
	rm -rf bin/
	go clean

docker-build: ## Build l'image Docker
	docker build -t $(DOCKER_IMAGE):$(VERSION) .
	docker build -t $(DOCKER_IMAGE):latest .

docker-run: ## Lance les containers Docker
	docker-compose up -d

docker-stop: ## Arrête les containers Docker
	docker-compose down

fmt: ## Formate le code
	go fmt ./...

lint: ## Lance le linter
	golangci-lint run

dev: ## Mode développement (hot reload)
	air

.DEFAULT_GOAL := help
