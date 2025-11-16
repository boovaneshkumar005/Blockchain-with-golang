.PHONY: build run test clean deps

# Build the blockchain node
build:
	@echo "Building blockchain node..."
	@go build -o bin/node cmd/node/main.go

# Run the node
run:
	@go run cmd/node/main.go

# Run tests
test:
	@go test ./... -v

# Clean build artifacts
clean:
	@rm -rf bin/
	@go clean

# Download dependencies
deps:
	@go mod download
	@go mod tidy

# Format code
fmt:
	@go fmt ./...

# Lint code
lint:
	@golangci-lint run

# Install dependencies
install: deps
	@echo "Dependencies installed"

