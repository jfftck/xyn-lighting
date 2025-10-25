#!/bin/bash

# Native cross-platform build script without Docker
# Uses Go's built-in cross-compilation capabilities

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/native-cross"

echo "Building ${APP_NAME} v${APP_VERSION} using native Go cross-compilation..."

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Build flags
LDFLAGS="-s -w"

# Function to build for a platform
build_platform() {
    local os=$1
    local arch=$2
    local ext=$3
    local output_name="${APP_NAME}-${APP_VERSION}-${os}-${arch}${ext}"
    local output_dir="${BUILD_DIR}/${os}-${arch}"
    
    echo ""
    echo "Building for ${os}/${arch}..."
    
    mkdir -p "${output_dir}"
    
    # Set environment variables for cross-compilation
    export GOOS=${os}
    export GOARCH=${arch}
    export CGO_ENABLED=0  # Disable CGO for cross-compilation
    
    if go build -ldflags="${LDFLAGS}" -o "${output_dir}/${output_name}" . 2>/dev/null; then
        echo "✓ Built: ${output_name} ($(du -h "${output_dir}/${output_name}" | cut -f1))"
        return 0
    else
        echo "⚠ Failed: ${os}/${arch} (CGO dependencies or unsupported platform)"
        return 1
    fi
}

# Reset environment
unset GOOS GOARCH CGO_ENABLED

echo ""
echo "Note: This uses native Go cross-compilation with CGO disabled."
echo "Some Fyne features may not work properly without CGO."
echo "For full Fyne compatibility, use fyne-cross with Docker."
echo ""

# Build for common platforms
echo "Building for common platforms..."

# Linux
build_platform "linux" "amd64" ""
build_platform "linux" "arm64" ""

# Windows  
build_platform "windows" "amd64" ".exe"
build_platform "windows" "arm64" ".exe"

# macOS
build_platform "darwin" "amd64" ""
build_platform "darwin" "arm64" ""

# FreeBSD (bonus)
build_platform "freebsd" "amd64" ""

echo ""
echo "Build summary:"
echo "=============="
find "${BUILD_DIR}" -name "${APP_NAME}-*" -type f -exec ls -lh {} \;

echo ""
echo "Native cross-compilation completed!"
echo "Binaries are in: ${BUILD_DIR}/"
echo ""
echo "⚠ Important Notes:"
echo "- These binaries are built with CGO disabled"
echo "- Some Fyne features may not work (system tray, native dialogs, etc.)"
echo "- For production builds, use fyne-cross with Docker for full compatibility"
echo "- Test thoroughly on target platforms before distribution"