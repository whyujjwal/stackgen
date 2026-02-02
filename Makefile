.PHONY: build build-all clean install test run help

# Variables
BINARY_NAME=scaffold
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DIR=dist
BIN_DIR=bin

# Go build flags
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

help: ## Show this help message
	@echo "Project Scaffold Agent - Makefile"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

build: ## Build for current platform
	@echo "Building for current platform..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/scaffold

build-all: ## Build for all platforms (Linux, macOS, Windows)
	@echo "Building for all platforms..."
	@mkdir -p $(BUILD_DIR)

	# Linux AMD64
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/scaffold_linux_amd64 ./cmd/scaffold

	# Linux ARM64
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/scaffold_linux_arm64 ./cmd/scaffold

	# macOS AMD64
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/scaffold_darwin_amd64 ./cmd/scaffold

	# macOS ARM64 (Apple Silicon)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/scaffold_darwin_arm64 ./cmd/scaffold

	# Windows AMD64
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/scaffold_windows_amd64.exe ./cmd/scaffold

	@echo "✓ All builds complete in $(BUILD_DIR)/"

build-npm: build-all ## Build and prepare for npm distribution
	@echo "Preparing npm package..."
	@mkdir -p $(BIN_DIR)
	@cp $(BUILD_DIR)/scaffold_darwin_amd64 $(BIN_DIR)/scaffold-darwin-x64
	@cp $(BUILD_DIR)/scaffold_darwin_arm64 $(BIN_DIR)/scaffold-darwin-arm64
	@cp $(BUILD_DIR)/scaffold_linux_amd64 $(BIN_DIR)/scaffold-linux-x64
	@cp $(BUILD_DIR)/scaffold_linux_arm64 $(BIN_DIR)/scaffold-linux-arm64
	@cp $(BUILD_DIR)/scaffold_windows_amd64.exe $(BIN_DIR)/scaffold-win32-x64.exe
	@echo "✓ NPM package ready"

install: build ## Build and install to /usr/local/bin
	@echo "Installing to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✓ Installed successfully"

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR) $(BIN_DIR)
	@echo "✓ Clean complete"

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

run: build ## Build and run with example project
	@echo "Running scaffold..."
	@$(BUILD_DIR)/$(BINARY_NAME) init --help

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies ready"

dev: ## Run in development mode
	go run ./cmd/scaffold init

.DEFAULT_GOAL := help
