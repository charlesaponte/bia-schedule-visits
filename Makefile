.PHONY: help run build test test-coverage lint swagger mock docker-up docker-down clean

# Variables
APP_NAME=bia-go-template-mvc
MAIN_PATH=./cmd/api
BINARY_NAME=main
DOCKER_COMPOSE=docker-compose

# Help command
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development
run: ## Run the application locally
	@echo "Starting application..."
	go run $(MAIN_PATH)/main.go

dev: ## Run with hot reload using Air
	@echo "Starting application with hot reload..."
	air -c .air.toml

# Build
build: ## Build the application
	@echo "Building application..."
	go build -o $(BINARY_NAME) $(MAIN_PATH)/main.go
	@echo "✓ Build complete: $(BINARY_NAME)"

build-linux: ## Build for Linux
	@echo "Building for Linux..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux $(MAIN_PATH)/main.go
	@echo "✓ Build complete: $(BINARY_NAME)-linux"

# Testing
test: ## Run all tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	@echo "\nCoverage report:"
	go tool cover -func=coverage.out
	@echo "\nGenerating HTML coverage report..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v -tags=integration ./...

# Code Quality
lint: ## Run linter
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint is not installed. Install it with: brew install golangci-lint"; \
		exit 1; \
	fi

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...
	@echo "✓ Vet complete"

# Swagger
swagger: ## Generate Swagger documentation
	@echo "Generating Swagger docs..."
	@if command -v swag > /dev/null; then \
		swag init -g cmd/api/main.go --output ./docs; \
		echo "✓ Swagger docs generated"; \
	else \
		echo "swag is not installed. Install it with: go install github.com/swaggo/swag/cmd/swag@latest"; \
		exit 1; \
	fi

# Mocks
mock: ## Generate mocks using mockery
	@echo "Generating mocks..."
	@if command -v mockery > /dev/null; then \
		mockery --all --dir=./internal --output=./mocks; \
		echo "✓ Mocks generated in ./mocks"; \
	else \
		echo "mockery is not installed. Install it with: brew install mockery or go install github.com/vektra/mockery/v2@latest"; \
		exit 1; \
	fi

# Docker
docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	$(DOCKER_COMPOSE) up -d
	@echo "✓ Containers started"
	@echo "Waiting for services to be healthy..."
	@sleep 5
	@echo "✓ Services ready"

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	$(DOCKER_COMPOSE) down
	@echo "✓ Containers stopped"

docker-logs: ## Show Docker logs
	$(DOCKER_COMPOSE) logs -f

docker-ps: ## Show running containers
	$(DOCKER_COMPOSE) ps

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .
	@echo "✓ Docker image built: $(APP_NAME):latest"

docker-build-dev: ## Build development Docker image
	@echo "Building development Docker image..."
	docker build -f Dockerfile.dev -t $(APP_NAME):dev .
	@echo "✓ Docker image built: $(APP_NAME):dev"

# Database Migrations
# NOTE: Migrations are now handled automatically by bia-commons-go on app startup
# The application will run migrations from ./migrations automatically when DBMigrationsPath is configured
# To disable: Set environment variable RUN_MIGRATIONS=false

migrate-info: ## Show migration information
	@echo "ℹ️  Database Migrations Information"
	@echo ""
	@echo "Migrations are handled automatically by bia-commons-go:"
	@echo "  - Migrations run automatically on app startup"
	@echo "  - Migration files location: ./migrations"
	@echo "  - To disable: Set RUN_MIGRATIONS=false"
	@echo ""
	@echo "Migration files in ./migrations:"
	@ls -1 migrations/*.sql 2>/dev/null || echo "  No migration files found"
	@echo ""
	@echo "To create new migrations, use golang-migrate:"
	@echo "  migrate create -ext sql -dir ./migrations -seq migration_name"

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	@echo "✓ Dependencies downloaded"

deps-tidy: ## Tidy dependencies
	@echo "Tidying dependencies..."
	go mod tidy
	@echo "✓ Dependencies tidied"

deps-vendor: ## Vendor dependencies
	@echo "Vendoring dependencies..."
	go mod vendor
	@echo "✓ Dependencies vendored"

# Clean
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-linux
	rm -f coverage.out coverage.html
	rm -rf tmp/
	rm -rf vendor/
	@echo "✓ Clean complete"

clean-all: clean docker-down ## Clean everything including Docker volumes
	@echo "Removing Docker volumes..."
	$(DOCKER_COMPOSE) down -v
	@echo "✓ All clean"

# Setup
setup: deps swagger ## Setup project (install dependencies and generate docs)
	@echo "Setting up project..."
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "✓ Created .env file from .env.example"; \
	fi
	@echo "✓ Setup complete"
	@echo "\nNext steps:"
	@echo "  1. Update .env file with your configuration"
	@echo "  2. Run 'make docker-up' to start services"
	@echo "  3. Run 'make run' to start the application"
	@echo "     (migrations run automatically on startup)"

# All-in-one commands
start: docker-up run ## Start everything (Docker + app with auto-migrations)

restart: docker-down start ## Restart everything

# Install tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/vektra/mockery/v2@latest
	go install github.com/cosmtrek/air@latest
	@echo "✓ Tools installed"
	@echo ""
	@echo "Optional: Install golang-migrate for manual migration operations:"
	@echo "  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"