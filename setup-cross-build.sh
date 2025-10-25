#!/bin/bash

# Setup script for cross-platform building with fyne-cross
# Installs fyne-cross and checks Docker setup

set -e

echo "Setting up cross-platform build environment for XynLighting..."

# Check if Go is installed
if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go is not installed"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "✓ Go is installed: $(go version)"

# Check if Docker is installed
if ! command -v docker >/dev/null 2>&1; then
    echo ""
    echo "Error: Docker is not installed"
    echo "Please install Docker from https://www.docker.com/get-started"
    echo ""
    echo "Platform-specific installation:"
    echo "  macOS: brew install --cask docker"
    echo "  Ubuntu/Debian: sudo apt-get install docker.io"
    echo "  Windows: Download Docker Desktop"
    exit 1
fi

echo "✓ Docker is installed: $(docker --version)"

# Check if Docker is running
if ! docker info >/dev/null 2>&1; then
    echo ""
    echo "⚠ Docker is installed but not running"
    echo "Please start Docker and run this script again"
    echo ""
    echo "To start Docker:"
    echo "  macOS/Windows: Start Docker Desktop application"
    echo "  Linux: sudo systemctl start docker"
    exit 1
fi

echo "✓ Docker is running"

# Install fyne-cross
echo ""
echo "Installing fyne-cross..."

if go install github.com/fyne-io/fyne-cross@latest; then
    echo "✓ fyne-cross installed successfully"
else
    echo "✗ Failed to install fyne-cross"
    exit 1
fi

# Verify fyne-cross installation
if command -v fyne-cross >/dev/null 2>&1; then
    echo "✓ fyne-cross is available: $(fyne-cross version 2>/dev/null || echo "installed")"
else
    echo "⚠ fyne-cross installed but not in PATH"
    echo "Make sure $(go env GOPATH)/bin is in your PATH"
    echo "Add this to your shell profile:"
    echo "  export PATH=\$PATH:$(go env GOPATH)/bin"
fi

# Pull Docker images (optional but recommended)
echo ""
echo "Pre-pulling Docker images (this may take a while)..."
echo "You can skip this step and images will be pulled automatically during builds"

read -p "Pull Docker images now? [y/N]: " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Pulling base images..."
    
    # Pull common base images used by fyne-cross
    docker pull fyneio/fyne-cross:linux-amd64 || echo "⚠ Failed to pull linux-amd64 image"
    docker pull fyneio/fyne-cross:windows-amd64 || echo "⚠ Failed to pull windows-amd64 image"
    docker pull fyneio/fyne-cross:darwin-amd64 || echo "⚠ Failed to pull darwin-amd64 image"
    
    echo "✓ Docker images pulled"
else
    echo "Skipping Docker image pre-pull"
fi

echo ""
echo "Setup completed successfully! 🎉"
echo ""
echo "Available build scripts:"
echo "  ./build-cross-simple.sh    - Build for common platforms (Linux, Windows, macOS)"
echo "  ./build-cross.sh           - Build for all platforms and architectures"
echo "  ./build-cross-package.sh   - Build and create distributable packages"
echo ""
echo "Example usage:"
echo "  ./build-cross-simple.sh"
echo ""
echo "For more information about fyne-cross:"
echo "  https://github.com/fyne-io/fyne-cross"