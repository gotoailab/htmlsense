.PHONY: build install clean test run help

# Binary name
BINARY_NAME=htmlsense
CMD_PATH=./cmd/htmlsense

# Build flags
LDFLAGS=-ldflags "-s -w"
BUILD_FLAGS=$(LDFLAGS)

# Default target
.DEFAULT_GOAL := help

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@go build $(BUILD_FLAGS) -o build/$(BINARY_NAME) $(CMD_PATH)
	@echo "Binary built: build/$(BINARY_NAME)"

install: ## Install the binary to GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	@go install $(BUILD_FLAGS) $(CMD_PATH)
	@echo "Installed to $$(go env GOPATH)/build/$(BINARY_NAME)"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf build/
	@go clean
	@echo "Clean complete"

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./... || echo "Note: golangci-lint not installed, skipping..."

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete"

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet complete"

run: build ## Build and run the binary with example
	@echo "Running $(BINARY_NAME)..."
	@./build/$(BINARY_NAME) -help

example: build ## Run with example HTML file
	@echo "Running example..."
	@if [ -f example.html ]; then \
		./build/$(BINARY_NAME) -html example.html -output text; \
	else \
		echo "example.html not found, creating a sample..."; \
		echo '<html><body><div class="container"><h1>Title</h1><p>Content</p></div></body></html>' > example.html; \
		./build/$(BINARY_NAME) -html example.html -output text; \
	fi

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

check: fmt vet test ## Run all checks (format, vet, test)

release: clean ## Build release binaries
	@echo "Building release binaries..."
	@mkdir -p bin
	@GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o build/$(BINARY_NAME)-linux-amd64 $(CMD_PATH)
	@GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) -o build/$(BINARY_NAME)-darwin-amd64 $(CMD_PATH)
	@GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) -o build/$(BINARY_NAME)-darwin-arm64 $(CMD_PATH)
	@GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o build/$(BINARY_NAME)-windows-amd64.exe $(CMD_PATH)
	@echo "Release binaries built in build/"

