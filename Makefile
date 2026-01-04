# Makefile for ISO 13053-2 Six Sigma SDK

# Variables
APP_NAME=iso13053
CLI_BINARY=./bin/$(APP_NAME)
MCP_BINARY=./bin/$(APP_NAME)-mcp
GO=go
GOFLAGS=-v

# Directories
CMD_DIR=./cmd/cli
MCP_DIR=./cmd/mcp
BUILD_DIR=./bin

.PHONY: all build build-cli build-mcp clean test lint fmt deps help

# Default target
all: build

## build: Build all binaries
build: deps build-cli build-mcp
	@echo "All builds complete: $(CLI_BINARY), $(MCP_BINARY)"

## build-cli: Build CLI binary only
build-cli:
	@echo "Building CLI..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(CLI_BINARY) $(CMD_DIR)

## build-mcp: Build MCP server binary only
build-mcp:
	@echo "Building MCP server..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(MCP_BINARY) $(MCP_DIR)

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "Clean complete"

## test: Run all tests
test:
	@echo "Running tests..."
	$(GO) test -v ./...

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -cover ./...
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## test-integration: Run integration tests
test-integration:
	@echo "Running integration tests..."
	$(GO) test -tags=integration ./...

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

## lint: Run linters
lint:
	@echo "Running linters..."
	@if command -v golint >/dev/null 2>&1; then \
		golint ./...; \
	else \
		echo "golint not installed - install with: go install github.com/golangci/golint/cmd/golint@latest"; \
	fi

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GO) vet ./...

## check: Run all checks
check: fmt vet lint
	@echo "All checks complete"

## run: Run CLI application
run: build-cli
	@echo "Running $(APP_NAME) CLI..."
	./$(CLI_BINARY) --help

## run-mcp: Run MCP server
run-mcp: build-mcp
	@echo "Running $(APP_NAME) MCP server..."
	./$(MCP_BINARY)

## install: Install binary to GOPATH/bin
install:
	@echo "Installing $(APP_NAME)..."
	$(GO) install $(GOFLAGS) $(CMD_DIR)
	@echo "Installed to $(GOBIN)/$(APP_NAME)"

## deps-update: Update dependencies
deps-update:
	@echo "Updating dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy

## verify: Verify dependencies
verify:
	@echo "Verifying dependencies..."
	$(GO) mod verify

## help: Show this help message
help:
	@echo "ISO 13053-2 Six Sigma SDK - Build System"
	@echo ""
	@echo "Usage:"
	@echo "  make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  all           Build all binaries (default)"
	@echo "  build         Build all binaries"
	@echo "  build-cli     Build CLI binary only"
	@echo "  build-mcp     Build MCP server binary only"
	@echo "  clean         Remove build artifacts"
	@echo "  test          Run all tests"
	@echo "  test-coverage Run tests with coverage report"
	@echo "  test-integration Run integration tests"
	@echo "  deps          Download dependencies"
	@echo "  deps-update   Update dependencies"
	@echo "  fmt           Format code with gofmt"
	@echo "  lint          Run linters"
	@echo "  vet           Run go vet"
	@echo "  check         Run all checks (fmt, vet, lint)"
	@echo "  run           Build and run CLI application"
	@echo "  run-mcp       Build and run MCP server"
	@echo "  install       Install binary to GOPATH/bin"
	@echo "  verify        Verify dependencies"
	@echo "  help          Show this help message"
