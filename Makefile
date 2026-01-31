.PHONY: build run test clean install deps docker-build docker-run lint fmt vet

# Variables
APP_NAME=cloudquantbot
CMD_DIR=./cmd
BUILD_DIR=./build
DOCKER_IMAGE=cloudquantbot:latest

# Build
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)/main.go
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run
run: build
	@echo "Running $(APP_NAME)..."
	@$(BUILD_DIR)/$(APP_NAME)

# Install
install:
	@echo "Installing $(APP_NAME)..."
	@go install $(CMD_DIR)/main.go
	@echo "Install complete: ~/go/bin/main"

# Dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

# Test
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Tests complete. Coverage report: coverage.html"

# Test without coverage
test-quick:
	@echo "Running quick tests..."
	@go test ./...

# Clean
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@rm -f *.log *.db
	@go clean
	@echo "Clean complete"

# Format
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .
	@echo "Formatting complete"

# Lint
lint:
	@echo "Linting..."
	@golangci-lint run ./...

# Vet
vet:
	@echo "Vetting..."
	@go vet ./...
	@echo "Vet complete"

# Check all (fmt, vet, lint, test)
check: fmt vet lint test

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Docker run
docker-run: docker-build
	@echo "Running Docker container..."
	@docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

# Docker stop
docker-stop:
	@echo "Stopping Docker containers..."
	@docker-compose down

# Docker logs
docker-logs:
	@docker-compose logs -f

# Setup (install deps)
setup: deps
	@echo "Setup complete"

# Development (watch and rebuild)
dev:
	@echo "Starting development mode..."
	@air

# Generate go.sum
mod:
	@go mod tidy
	@go mod verify

# Update dependencies
update:
	@go get -u ./...
	@go mod tidy

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Build and run the application"
	@echo "  install       - Install the application to GOPATH/bin"
	@echo "  deps          - Download and update dependencies"
	@echo "  test          - Run tests with coverage"
	@echo "  test-quick    - Run tests without coverage"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  vet           - Run go vet"
	@echo "  check         - Run fmt, vet, lint, and test"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Build and run Docker container"
	@echo "  docker-stop   - Stop Docker containers"
	@echo "  docker-logs   - Show Docker logs"
	@echo "  setup         - Setup project (deps)"
	@echo "  mod           - Tidy and verify go modules"
	@echo "  update        - Update dependencies"
	@echo "  help          - Show this help message"
