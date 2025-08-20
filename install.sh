#!/bin/bash

set -e

REPO="dhpradeep/dimag"
INSTALL_DIR="/usr/local/bin"
TEMP_DIR=$(mktemp -d)

echo "Installing dimag CLI tool..."

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64|amd64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

case "$OS" in
    linux|darwin)
        ;;
    *)
        echo "Unsupported OS: $OS"
        exit 1
        ;;
esac

echo "Detected OS: $OS, Architecture: $ARCH"

cd "$TEMP_DIR"

# Get latest release
echo "Fetching latest release..."
LATEST_RELEASE=$(curl -s "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$LATEST_RELEASE" ]; then
    echo "Could not determine latest release. Using v1.0.0"
    LATEST_RELEASE="v1.0.0"
fi

# Download binary
BINARY_NAME="dimag-${LATEST_RELEASE#v}-${OS}-${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/$REPO/releases/download/$LATEST_RELEASE/$BINARY_NAME"

echo "Downloading $BINARY_NAME..."
curl -L "$DOWNLOAD_URL" -o dimag.tar.gz || {
    echo "Failed to download from releases. Trying to build from source..."
    
    # Fallback: download source and build
    curl -L "https://github.com/$REPO/archive/main.tar.gz" -o source.tar.gz
    tar -xzf source.tar.gz
    cd dimag-main
    
    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        echo "Error: Go is required to build from source but not installed."
        echo "Please install Go from https://golang.org/dl/ or wait for binary releases."
        exit 1
    fi
    
    echo "Building dimag from source..."
    go mod download
    go build -o dimag main.go
    
    # Move binary to temp location
    mv dimag "$TEMP_DIR/dimag"
    cd "$TEMP_DIR"
}

# Extract binary if downloaded as tarball
if [ -f dimag.tar.gz ]; then
    tar -xzf dimag.tar.gz
fi

# Install binary
echo "Installing dimag to $INSTALL_DIR..."
if [ -w "$INSTALL_DIR" ]; then
    mv dimag "$INSTALL_DIR/dimag"
else
    sudo mv dimag "$INSTALL_DIR/dimag"
fi

# Make executable
if [ -w "$INSTALL_DIR/dimag" ]; then
    chmod +x "$INSTALL_DIR/dimag"
else
    sudo chmod +x "$INSTALL_DIR/dimag"
fi

# Clean up
cd /
rm -rf "$TEMP_DIR"

echo "✓ dimag installed successfully!"
echo ""
echo "Usage:"
echo "  dimag <message>              - Save last command with message"
echo "  dimag list (or ls)           - Show saved commands"
echo "  dimag search <query>         - Search commands"
echo "  dimag stats                  - Show statistics"
echo "  dimag use <id>               - Print a saved command for copy/paste"
echo "  dimag use <id> -e            - Execute a saved command"
echo "  dimag rm <id>                - Remove a saved command"
echo "  dimag --command <cmd> --message <msg> - Save custom command"
echo ""
echo "Run 'dimag --help' for more information"