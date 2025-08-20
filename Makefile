.PHONY: build install clean test run help all

# Variables
BINARY_NAME=dimag
VERSION=1.0.0
BUILD_DIR=dist
INSTALL_DIR=/usr/local/bin
GOFLAGS=-ldflags="-s -w -X main.Version=$(VERSION)"

# Default target
all: clean build

# Help target
help:
	@echo "Available targets:"
	@echo "  make build    - Build for current platform"
	@echo "  make install  - Build and install locally"
	@echo "  make clean    - Remove build artifacts"
	@echo "  make test     - Run tests"
	@echo "  make run      - Build and run"
	@echo "  make release  - Build for all platforms"
	@echo "  make help     - Show this help message"

# Build for current platform
build:
	go build $(GOFLAGS) -o $(BINARY_NAME) main.go
	@echo "✓ Built $(BINARY_NAME) successfully"

# Install locally
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_DIR)..."
	@if [ -w "$(INSTALL_DIR)" ]; then \
		cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME); \
	else \
		sudo cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME); \
	fi
	@echo "✓ Installed successfully"

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -rf $(BUILD_DIR)
	@echo "✓ Cleaned build artifacts"

# Run tests
test:
	go test -v ./...

# Build and run
run: build
	./$(BINARY_NAME)

# Build for all platforms
release: clean
	@mkdir -p $(BUILD_DIR)
	@echo "Building for multiple platforms..."
	
	# Linux AMD64
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	tar -czf $(BUILD_DIR)/$(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)
	rm $(BUILD_DIR)/$(BINARY_NAME)
	
	# Linux ARM64
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	tar -czf $(BUILD_DIR)/$(BINARY_NAME)-$(VERSION)-linux-arm64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)
	rm $(BUILD_DIR)/$(BINARY_NAME)
	
	# macOS AMD64
	GOOS=darwin GOARCH=amd64 go build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	tar -czf $(BUILD_DIR)/$(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)
	rm $(BUILD_DIR)/$(BINARY_NAME)
	
	# macOS ARM64
	GOOS=darwin GOARCH=arm64 go build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	tar -czf $(BUILD_DIR)/$(BINARY_NAME)-$(VERSION)-darwin-arm64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)
	rm $(BUILD_DIR)/$(BINARY_NAME)
	
	# Windows AMD64
	GOOS=windows GOARCH=amd64 go build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME).exe main.go
	zip -j $(BUILD_DIR)/$(BINARY_NAME)-$(VERSION)-windows-amd64.zip $(BUILD_DIR)/$(BINARY_NAME).exe
	rm $(BUILD_DIR)/$(BINARY_NAME).exe
	
	@echo "✓ Release artifacts created in $(BUILD_DIR)/"
	@ls -lh $(BUILD_DIR)/