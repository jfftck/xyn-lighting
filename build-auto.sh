#!/bin/bash

# Automatic build script that chooses the best available method
# Tries fyne-cross with Docker, falls back to native methods

set -e

APP_NAME="XynLighting"
APP_ID="com.tackettfam.xynlighting"
APP_VERSION="1.0.0"

echo "Auto-detecting best build method for ${APP_NAME}..."

# Function to check if Docker is available and working
check_docker() {
    if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
        return 0
    else
        return 1
    fi
}

# Function to check if fyne-cross is available
check_fyne_cross() {
    if command -v fyne-cross >/dev/null 2>&1; then
        return 0
    elif [ -f "$(go env GOPATH)/bin/fyne-cross" ]; then
        return 0
    else
        return 1
    fi
}

# Function to install fyne-cross
install_fyne_cross() {
    echo "Installing fyne-cross..."
    go install github.com/fyne-io/fyne-cross@latest
}

# Function to check if fyne command is available
check_fyne_cmd() {
    if command -v fyne >/dev/null 2>&1; then
        return 0
    else
        return 1
    fi
}

# Function to install fyne command
install_fyne_cmd() {
    echo "Installing fyne command..."
    go install fyne.io/fyne/v2/cmd/fyne@latest
}

echo ""
echo "Checking build environment..."

# Check Docker
if check_docker; then
    echo "✓ Docker is available and running"
    DOCKER_AVAILABLE=true
else
    echo "⚠ Docker is not available or not running"
    DOCKER_AVAILABLE=false
fi

# Check fyne-cross
if check_fyne_cross; then
    echo "✓ fyne-cross is available"
    FYNE_CROSS_AVAILABLE=true
else
    echo "⚠ fyne-cross is not installed"
    FYNE_CROSS_AVAILABLE=false
fi

# Check fyne command
if check_fyne_cmd; then
    echo "✓ fyne command is available"
    FYNE_CMD_AVAILABLE=true
else
    echo "⚠ fyne command is not installed"
    FYNE_CMD_AVAILABLE=false
fi

echo ""

# Choose build method
if [ "$DOCKER_AVAILABLE" = true ] && [ "$FYNE_CROSS_AVAILABLE" = true ]; then
    echo "🚀 Using fyne-cross with Docker (recommended for cross-platform)"
    echo "This will build for Linux, Windows, and macOS..."
    
    # Use the Go bin path if fyne-cross is not in PATH
    FYNE_CROSS_CMD="fyne-cross"
    if ! command -v fyne-cross >/dev/null 2>&1; then
        FYNE_CROSS_CMD="$(go env GOPATH)/bin/fyne-cross"
    fi
    
    BUILD_DIR="build/release/fyne-cross-auto"
    rm -rf "${BUILD_DIR}"
    mkdir -p "${BUILD_DIR}"
    
    # Build for common platforms
    echo "Building for Linux AMD64..."
    ${FYNE_CROSS_CMD} linux -arch=amd64 -app-id="${APP_ID}" -app-version="${APP_VERSION}" -output="${BUILD_DIR}/linux/${APP_NAME}" .
    
    echo "Building for Windows AMD64..."
    ${FYNE_CROSS_CMD} windows -arch=amd64 -app-id="${APP_ID}" -app-version="${APP_VERSION}" -output="${BUILD_DIR}/windows/${APP_NAME}" .
    
    echo "Building for macOS AMD64..."
    ${FYNE_CROSS_CMD} darwin -arch=amd64 -app-id="${APP_ID}" -app-version="${APP_VERSION}" -output="${BUILD_DIR}/macos/${APP_NAME}" .
    
    echo ""
    echo "✅ Cross-platform build completed with fyne-cross!"
    
elif [ "$FYNE_CMD_AVAILABLE" = true ] || [ "$FYNE_CROSS_AVAILABLE" = false ]; then
    echo "🔧 Using fyne package for current platform"
    echo "This will create a proper Fyne package for $(go env GOOS)/$(go env GOARCH)..."
    
    if [ "$FYNE_CMD_AVAILABLE" = false ]; then
        install_fyne_cmd
    fi
    
    ./build-fyne-package.sh
    
    echo ""
    echo "✅ Native platform build completed!"
    echo "💡 For cross-platform builds, install Docker and run this script again"
    
else
    echo "🔄 Using native Go cross-compilation (fallback)"
    echo "This will create basic binaries but some Fyne features may not work..."
    
    ./build-native-cross.sh
    
    echo ""
    echo "✅ Native cross-compilation completed!"
    echo "⚠ Warning: These binaries may have limited functionality"
    echo "💡 For full Fyne compatibility, install Docker and fyne-cross"
fi

echo ""
echo "Build method selection complete!"
echo ""
echo "Available build scripts:"
echo "  ./build-auto.sh           - This script (auto-detects best method)"
echo "  ./build-fyne-package.sh   - Native Fyne package for current platform"
echo "  ./build-native-cross.sh   - Go cross-compilation (limited functionality)"
echo "  ./build-cross-simple.sh   - fyne-cross for common platforms (requires Docker)"
echo "  ./setup-cross-build.sh    - Setup Docker and fyne-cross environment"