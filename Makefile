.PHONY: build frontend-build test test-e2e lint dev frontend-dev release clean

# Variables
BINARY_NAME := corvex
BUILD_DIR := bin
FRONTEND_DIR := frontend
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GOFLAGS := -trimpath
TAGS := embed

# Default target
all: build

# Build frontend assets
frontend-build:
	@echo "Building frontend..."
	cd $(FRONTEND_DIR) && npm ci && npm run build

# Build Go binary with embedded frontend
build: frontend-build
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build $(GOFLAGS) -tags "$(TAGS)" -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/corvex

# Development: run with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	@echo "Starting development servers..."
	@command -v air >/dev/null 2>&1 || { echo "Installing air..."; go install github.com/air-verse/air@latest; }
	air -c .air.toml

# Frontend dev server only
frontend-dev:
	cd $(FRONTEND_DIR) && npm run dev

# Run all Go tests
test:
	go test -v -race -count=1 ./internal/...

# Run e2e tests (requires built binary)
test-e2e: build
	go test -v -count=1 ./tests/e2e/...

# Lint Go code
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint..."; go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; }
	golangci-lint run ./...

# Lint frontend
lint-frontend:
	cd $(FRONTEND_DIR) && npx tsc --noEmit && npx eslint src --ext .ts,.tsx

# Full lint
lint-all: lint lint-frontend

# Release using goreleaser (requires goreleaser installed)
release:
	@command -v goreleaser >/dev/null 2>&1 || { echo "Installing goreleaser..."; go install github.com/goreleaser/goreleaser@latest; }
	goreleaser release --clean --snapshot

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	cd $(FRONTEND_DIR) && rm -rf dist node_modules/.vite

# Install tools
install-tools:
	go install github.com/air-verse/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/goreleaser/goreleaser@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Generate SQL queries (if using sqlc)
sqlc:
	sqlc generate

# Database migration (development)
migrate-dev:
	go run ./cmd/corvex migrate

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build frontend + Go binary (production)"
	@echo "  frontend-build - Build frontend only"
	@echo "  dev           - Start dev servers with hot reload (air)"
	@echo "  frontend-dev  - Start frontend dev server only"
	@echo "  test          - Run Go unit/integration tests"
	@echo "  test-e2e      - Run end-to-end tests"
	@echo "  lint          - Lint Go code"
	@echo "  lint-frontend - Lint frontend (TypeScript + ESLint)"
	@echo "  release       - Create release with goreleaser (cross-compile)"
	@echo "  clean         - Remove build artifacts"
	@echo "  install-tools - Install development tools"
	@echo "  sqlc          - Generate SQL code"
	@echo "  migrate-dev   - Run database migrations"