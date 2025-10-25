#!/bin/bash

# Simplified cross-platform build script using fyne-cross
# Builds for the most common platforms only

set -e

APP_NAME="XynLighting"
APP_ID="com.tackettfam.xynlighting"
BUILD_DIR="build/release/cross-platform-simple"

echo "Building ${APP_NAME} for common platforms using fyne-cross..."

# Check dependencies
if ! command -v fyne-cross >/dev/null 2>&1; then
    echo "Error: fyne-cross is not installed"
    echo "Install it with: go install github.com/fyne-io/fyne-cross@latest"
    exit 1
fi

if ! docker info >/dev/null 2>&1; then
    echo "Error: Docker is not running. Please start Docker and try again"
    exit 1
fi

# Clean up any old build artifacts in source directory
echo "Cleaning up old build artifacts..."
rm -f xynlighting test-build build.log *.AppImage *.AppImage.sha256
rm -rf appimage/ fyne-cross/

# Clean build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Build for the most common platforms
echo ""
echo "Building for Linux AMD64..."
fyne-cross linux -arch=amd64 -app-id="${APP_ID}" -output="${BUILD_DIR}/linux/${APP_NAME}" .

echo ""
echo "Building for Windows AMD64..."
fyne-cross windows -arch=amd64 -app-id="${APP_ID}" -output="${BUILD_DIR}/windows/${APP_NAME}" .

echo ""
echo "Building for macOS AMD64..."
fyne-cross darwin -arch=amd64 -app-id="${APP_ID}" -output="${BUILD_DIR}/macos/${APP_NAME}" .

echo ""
echo "Build completed! Files created in ${BUILD_DIR}:"
find "${BUILD_DIR}" -type f \( -name "*.exe" -o -name "*.app" -o -perm +111 \) -exec ls -lh {} \;
echo ""
echo "Note: All build outputs are in the build/release directory structure"