.PHONY: build clean install test run

# Binary name
BINARY=hdwallet-cli
VERSION=1.0.0

# Build flags
LDFLAGS=-ldflags "-s -w"

# Default target
all: build

# Build for current OS
build:
	go build $(LDFLAGS) -o $(BINARY) .

# Install to $GOPATH/bin
install:
	go install $(LDFLAGS) .

# Run with test mnemonic
run:
	go run . -new

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f $(BINARY) $(BINARY).exe
	rm -f *.json *.csv

# Build for all platforms
build-all: clean
	mkdir -p dist
	# Linux
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY)-linux-arm64 .
	# macOS
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY)-darwin-arm64 .
	# Windows
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-windows-amd64.exe .

# Update dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Lint
lint:
	golangci-lint run

# Help
help:
	@echo "Available targets:"
	@echo "  build      - Build for current OS"
	@echo "  install    - Install to GOPATH/bin"
	@echo "  run        - Run with new mnemonic"
	@echo "  test       - Run tests"
	@echo "  clean      - Remove build artifacts"
	@echo "  build-all  - Build for all platforms"
	@echo "  deps       - Update dependencies"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run linter"
