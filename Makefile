# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=ecommerce-api
BINARY_UNIX=$(BINARY_NAME)_unix

# Database parameters
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=ecommerce_db
DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

# Docker parameters
DOCKER_COMPOSE=docker-compose

.PHONY: all build clean test coverage deps help

all: test build

## Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/api

## Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v ./cmd/api

## Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

## Run tests
test:
	$(GOTEST) -v ./...

## Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

## Run integration tests
test-integration:
	$(GOTEST) -v -tags=integration ./tests/...

## Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

## Update dependencies
deps-update:
	$(GOMOD) tidy
	$(GOGET) -u ./...

## Run the application
run:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/api
	./$(BINARY_NAME)

## Run all services with Docker Compose
run-docker:
	$(DOCKER_COMPOSE) up --build

## Run services in background
run-docker-bg:
	$(DOCKER_COMPOSE) up -d --build

## Stop Docker services
stop-docker:
	$(DOCKER_COMPOSE) down

## View Docker logs
logs-docker:
	$(DOCKER_COMPOSE) logs -f

## Database migrations
migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(VERSION)

## Create new migration
migration:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations $$name

## Database operations
db-create:
	createdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME)

db-drop:
	dropdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME)

db-reset: db-drop db-create migrate-up

## Code generation
gen-proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/*.proto

gen-swagger:
	swag init -g cmd/api/main.go -o docs

gen-mocks:
	mockgen -source=internal/services/user.go -destination=tests/mocks/user_service.go
	mockgen -source=internal/services/product.go -destination=tests/mocks/product_service.go
	mockgen -source=internal/services/order.go -destination=tests/mocks/order_service.go

## Linting and formatting
lint:
	golangci-lint run

fmt:
	$(GOCMD) fmt ./...

vet:
	$(GOCMD) vet ./...

## Install development tools
install-tools:
	$(GOGET) -u github.com/swaggo/swag/cmd/swag
	$(GOGET) -u github.com/golang/mock/mockgen
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint

## Load test data
seed-data:
	$(GOCMD) run scripts/seed.go

## Performance testing
load-test:
	hey -n 1000 -c 10 http://localhost:8080/health

## Security scan
security-scan:
	gosec ./...

## Check for vulnerabilities
vuln-check:
	govulncheck ./...

## Help
help:
	@echo "Available commands:"
	@echo "  build          Build the application"
	@echo "  build-linux    Build for Linux"
	@echo "  clean          Clean build files"
	@echo "  test           Run tests"
	@echo "  test-coverage  Run tests with coverage"
	@echo "  deps           Download dependencies"
	@echo "  run            Run the application"
	@echo "  run-docker     Run with Docker Compose"
	@echo "  migrate-up     Run database migrations"
	@echo "  migrate-down   Rollback database migrations"
	@echo "  gen-swagger    Generate Swagger documentation"
	@echo "  lint           Run linter"
	@echo "  fmt            Format code"
	@echo "  help           Show this help message"