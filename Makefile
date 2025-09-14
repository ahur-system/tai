# TAI (TerminalAI) Makefile
# Version: 0.0.1

VERSION = 0.1.0
BINARY_NAME = tai
PACKAGE = github.com/ahur-system/tai

# Go parameters
GOCMD = go
GOBUILD = $(GOCMD) build
GOCLEAN = $(GOCMD) clean
GOTEST = $(GOCMD) test
GOGET = $(GOCMD) get
GOMOD = $(GOCMD) mod

# Build flags
LDFLAGS = -ldflags "-X main.Version=$(VERSION)"

# Cross compilation targets
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64
BUILD_DIR = build

# Default target
.PHONY: all
all: test build

# Build for current platform
.PHONY: build
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .

# Build for all platforms
.PHONY: build-all
build-all: clean
	@echo "Building for all platforms..."
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		OS=$$(echo $$platform | cut -d'/' -f1); \
		ARCH=$$(echo $$platform | cut -d'/' -f2); \
		OUTPUT_NAME=$(BINARY_NAME)-$(VERSION)-$$OS-$$ARCH; \
		if [ "$$OS" = "windows" ]; then OUTPUT_NAME=$$OUTPUT_NAME.exe; fi; \
		echo "Building $$OUTPUT_NAME..."; \
		GOOS=$$OS GOARCH=$$ARCH $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$$OUTPUT_NAME .; \
	done
	@echo "Build complete. Binaries in $(BUILD_DIR)/"

# Test
.PHONY: test
test:
	$(GOTEST) -v ./...

# Clean build artifacts
.PHONY: clean
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)

# Tidy dependencies
.PHONY: tidy
tidy:
	$(GOMOD) tidy

# Install for current user
.PHONY: install-user
install-user: build
	@mkdir -p ~/.local/bin
	cp $(BINARY_NAME) ~/.local/bin/
	@echo "TAI installed to ~/.local/bin/$(BINARY_NAME)"
	@echo "Make sure ~/.local/bin is in your PATH"

# Install system-wide (requires sudo)
.PHONY: install
install: build
	cp $(BINARY_NAME) /usr/local/bin/
	@echo "TAI installed to /usr/local/bin/$(BINARY_NAME)"

# Uninstall from user directory
.PHONY: uninstall-user
uninstall-user:
	rm -f ~/.local/bin/$(BINARY_NAME)
	@echo "TAI removed from ~/.local/bin/"

# Uninstall system-wide (requires sudo)
.PHONY: uninstall
uninstall:
	rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "TAI removed from /usr/local/bin/"

# Development helpers
.PHONY: run
run: build
	./$(BINARY_NAME)

# Run with arguments
.PHONY: run-help
run-help: build
	./$(BINARY_NAME) --help

.PHONY: run-version
run-version: build
	./$(BINARY_NAME) version

.PHONY: run-chat
run-chat: build
	./$(BINARY_NAME) chat

# Lint (requires golangci-lint)
.PHONY: lint
lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	$(GOCMD) fmt ./...

# Check for security issues (requires gosec)
.PHONY: security
security:
	@which gosec > /dev/null || (echo "gosec not installed. Install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest" && exit 1)
	gosec ./...

# Package creation targets (for future versions)
.PHONY: package-deb
package-deb:
	@echo "DEB package creation will be implemented in v0.2.0"

.PHONY: package-rpm
package-rpm:
	@echo "RPM package creation will be implemented in v0.2.0"

.PHONY: package-arch
package-arch:
	@echo "Arch package creation will be implemented in v0.2.0"

.PHONY: package-all
package-all: package-deb package-rpm package-arch

# Release preparation
.PHONY: release-prep
release-prep: clean tidy test build-all
	@echo "Release $(VERSION) prepared"
	@echo "Binaries built for all platforms in $(BUILD_DIR)/"
	@ls -la $(BUILD_DIR)/

# Quick development cycle
.PHONY: dev
dev: clean tidy fmt test build

# Show build information
.PHONY: info
info:
	@echo "TAI (TerminalAI) Build Information"
	@echo "=================================="
	@echo "Version: $(VERSION)"
	@echo "Binary: $(BINARY_NAME)"
	@echo "Package: $(PACKAGE)"
	@echo "Go version: $$($(GOCMD) version)"
	@echo "Build platforms: $(PLATFORMS)"

# Help
.PHONY: help
help:
	@echo "TAI (TerminalAI) Makefile - Version $(VERSION)"
	@echo ""
	@echo "Available targets:"
	@echo "  build         Build for current platform"
	@echo "  build-all     Build for all platforms"
	@echo "  test          Run tests"
	@echo "  clean         Clean build artifacts"
	@echo "  tidy          Tidy Go dependencies"
	@echo "  install-user  Install to ~/.local/bin (user only)"
	@echo "  install       Install to /usr/local/bin (system-wide, requires sudo)"
	@echo "  uninstall-user Remove from ~/.local/bin"
	@echo "  uninstall     Remove from /usr/local/bin (requires sudo)"
	@echo "  run           Build and run TAI"
	@echo "  run-help      Run with --help"
	@echo "  run-version   Run version command"
	@echo "  run-chat      Run chat command"
	@echo "  fmt           Format code"
	@echo "  lint          Run linter (requires golangci-lint)"
	@echo "  security      Security check (requires gosec)"
	@echo "  release-prep  Prepare release (build all platforms)"
	@echo "  dev           Quick development cycle (clean, tidy, fmt, test, build)"
	@echo "  info          Show build information"
	@echo "  help          Show this help message"
