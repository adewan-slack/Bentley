.PHONY: build install uninstall clean run

# Binary name
BINARY_NAME := bentley

# Installation prefix
PREFIX ?= /usr/local/bin

# Version (can be overridden)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# Go build flags
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

# Build the binary
build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

# Install to PREFIX (default: /usr/local/bin)
install: build
	@echo "Installing $(BINARY_NAME) to $(PREFIX)..."
	@mkdir -p $(PREFIX)
	@cp $(BINARY_NAME) $(PREFIX)/$(BINARY_NAME)
	@chmod +x $(PREFIX)/$(BINARY_NAME)
	@echo "Done! Run '$(BINARY_NAME)' from anywhere."

# Uninstall from PREFIX
uninstall:
	@echo "Removing $(BINARY_NAME) from $(PREFIX)..."
	@rm -f $(PREFIX)/$(BINARY_NAME)
	@echo "Done!"

# Clean build artifacts
clean:
	@rm -f $(BINARY_NAME)
	@echo "Cleaned build artifacts."

# Run without installing
run: build
	./$(BINARY_NAME)

# Run with a specific user
run-user: build
	./$(BINARY_NAME) --user=$(USER)

# Development: run with go run
dev:
	go run . $(ARGS)

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run tests
test:
	go test -v ./...

# Show help
help:
	@echo "Bentley - GitHub PR Dashboard"
	@echo ""
	@echo "Available targets:"
	@echo "  build      - Build the binary"
	@echo "  install    - Install to $(PREFIX) (may need sudo)"
	@echo "  uninstall  - Remove from $(PREFIX)"
	@echo "  clean      - Remove build artifacts"
	@echo "  run        - Build and run"
	@echo "  dev        - Run with go run (faster for development)"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run linter"
	@echo "  test       - Run tests"
	@echo ""
	@echo "Variables:"
	@echo "  PREFIX     - Installation directory (default: /usr/local/bin)"
	@echo "  VERSION    - Version string (default: git describe or 'dev')"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make install"
	@echo "  sudo make install PREFIX=/usr/bin"
	@echo "  make dev ARGS='--user=octocat'"
