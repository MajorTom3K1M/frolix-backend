.PHONY: help build test clean proto-gen docker-up docker-down dev-setup

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Variables
PROTO_DIR=api/proto
SERVICES=api-gateway user-service game-service match-service

# Install development dependencies
dev-setup: ## Install development dependencies
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Development setup complete!"

# Generate protobuf files
proto-gen: ## Generate Go code from proto files
	@echo "Generating protobuf files..."
	@mkdir -p $(PROTO_DIR)/user $(PROTO_DIR)/game $(PROTO_DIR)/match
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/user.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/game.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/match.proto
	@echo "Protobuf generation complete!"

# Build all services
build: proto-gen ## Build all services
	@echo "Building all services..."
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		cd services/$$service && go build -o ../../build/$$service ./cmd/; \
		cd ../..; \
	done
	@echo "Build complete!"

# Run tests
test: ## Run tests for all services
	@echo "Running tests..."
	go test ./...
	@echo "Tests complete!"

# Clean build artifacts
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf build/
	rm -f $(PROTO_DIR)/*.pb.go
	rm -f $(PROTO_DIR)/*_grpc.pb.go
	@echo "Clean complete!"

# Docker commands
docker-build: ## Build Docker images for all services
	@echo "Building Docker images..."
	@for service in $(SERVICES); do \
		echo "Building $$service image..."; \
		docker build -f deployments/docker/$$service.Dockerfile -t amath-$$service .; \
	done
	@echo "Docker build complete!"

docker-up: ## Start all services with docker-compose
	@echo "Starting services with docker-compose..."
	docker-compose up -d
	@echo "Services started!"

docker-down: ## Stop all services
	@echo "Stopping services..."
	docker-compose down
	@echo "Services stopped!"

docker-logs: ## View logs from all services
	docker-compose logs -f

# Development commands
dev: ## Start development environment
	@echo "Starting development environment..."
	docker-compose -f docker-compose.dev.yml up -d postgres redis
	@echo "Development dependencies started!"

migrate-up: ## Run database migrations up
	@echo "Running database migrations..."
	go run services/user-service/cmd/migrate/main.go up

migrate-down: ## Run database migrations down
	@echo "Reverting database migrations..."
	go run services/user-service/cmd/migrate/main.go down

# Linting and formatting
lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	go fmt ./...

# Security scanning
security: ## Run security scan
	gosec ./...

# Dependency management
mod-tidy: ## Clean up go modules
	@for service in $(SERVICES); do \
		echo "Tidying $$service..."; \
		cd services/$$service && go mod tidy; \
		cd ../..; \
	done
	@for pkg in config database redis jwt logger; do \
		echo "Tidying pkg/$$pkg..."; \
		cd pkg/$$pkg && go mod tidy; \
		cd ../..; \
	done