.PHONY: help build test clean examples install

# Default target
help:
	@echo "Available targets:"
	@echo "  build     - Build the project"
	@echo "  test      - Run tests"
	@echo "  clean     - Clean build artifacts"
	@echo "  examples  - Run examples"
	@echo "  install   - Install the package"
	@echo "  docs      - Generate documentation"
	@echo "  fmt       - Format code"
	@echo "  lint      - Run linter"

# Build the project
build:
	@echo "Building go-httpx..."
	go build -o bin/go-httpx .

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf coverage/
	go clean

# Run examples
examples:
	@echo "Running examples..."
	cd examples && go run main.go

# Install the package
install:
	@echo "Installing go-httpx..."
	go install .

# Generate documentation
docs:
	@echo "Generating documentation..."
	godoc -http=:6060

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Check for security vulnerabilities
security:
	@echo "Checking for security vulnerabilities..."
	gosec ./...

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. ./...

# Show test coverage
coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Build for different platforms
build-all: build-linux build-windows build-darwin

build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/go-httpx-linux-amd64 .

build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o bin/go-httpx-windows-amd64.exe .

build-darwin:
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o bin/go-httpx-darwin-amd64 .

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	go mod tidy
	go mod download
	@echo "Development environment ready!"

# Check dependencies
deps:
	@echo "Checking dependencies..."
	go mod verify
	go list -m all

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# Create release
release:
	@echo "Creating release..."
	@read -p "Enter version (e.g., v1.0.0): " version; \
	git tag $$version; \
	git push origin $$version; \
	echo "Release $$version created!"

# Show project info
info:
	@echo "Project: go-httpx"
	@echo "Version: $(shell git describe --tags --always --dirty)"
	@echo "Go version: $(shell go version)"
	@echo "Module: $(shell go list -m)" 