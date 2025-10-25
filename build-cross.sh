#!/bin/bash

# Cross-platform build script using fyne-cross
# Builds XynLighting for Windows, macOS, and Linux using Docker

set -e

APP_NAME="XynLighting"
APP_ID="com.tackettfam.xynlighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/cross-platform"

echo "Building ${APP_NAME} v${APP_VERSION} using fyne-cross..."

# Check if fyne-cross is installed
if ! command -v fyne-cross >/dev/null 2>&1; then
    echo "Error: fyne-cross is not installed"
    echo "Install it with: go install github.com/fyne-io/fyne-cross@latest"
    echo "Also ensure Docker is installed and running"
    exit 1
fi

# Check if Docker is running
if ! docker info >/dev/null 2>&1; then
    echo "Error: Docker is not running"
    echo "Please start Docker and try again"
    exit 1
fi

# Clean up any old build artifacts in source directory
echo "Cleaning up old build artifacts..."
rm -f xynlighting test-build build.log *.AppImage *.AppImage.sha256
rm -rf appimage/ fyne-cross/

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Common build flags
COMMON_FLAGS="-app-id=${APP_ID} -app-version=${APP_VERSION}"

# Function to build for a platform
build_platform() {
    local platform=$1
    local arch=$2
    local extra_flags=$3
    
    echo ""
    echo "Building for ${platform}/${arch}..."
    
    local output_dir="${BUILD_DIR}/${platform}-${arch}"
    mkdir -p "${output_dir}"
    
    if fyne-cross ${platform} ${COMMON_FLAGS} ${extra_flags} -arch=${arch} -output="${output_dir}/${APP_NAME}" .; then
        echo "✓ Built: ${platform}/${arch}"
        
        # List the created files
        echo "  Files created:"
        find "${output_dir}" -type f -exec basename {} \; | sed 's/^/    /'
        
        return 0
    else
        echo "✗ Failed: ${platform}/${arch}"
        return 1
    fi
}

# Build for all platforms
echo ""
echo "Starting cross-platform builds..."

# Linux builds
build_platform "linux" "amd64" ""
build_platform "linux" "arm64" ""

# Windows builds
build_platform "windows" "amd64" ""
build_platform "windows" "arm64" ""

# macOS builds
build_platform "darwin" "amd64" ""
build_platform "darwin" "arm64" ""

# Create universal macOS binary if both builds succeeded
if [ -d "${BUILD_DIR}/darwin-amd64" ] && [ -d "${BUILD_DIR}/darwin-arm64" ]; then
    echo ""
    echo "Creating universal macOS binary..."
    
    UNIVERSAL_DIR="${BUILD_DIR}/darwin-universal"
    mkdir -p "${UNIVERSAL_DIR}"
    
    # Find the app bundles
    AMD64_APP=$(find "${BUILD_DIR}/darwin-amd64" -name "*.app" -type d | head -1)
    ARM64_APP=$(find "${BUILD_DIR}/darwin-arm64" -name "*.app" -type d | head -1)
    
    if [ -n "$AMD64_APP" ] && [ -n "$ARM64_APP" ]; then
        # Copy the AMD64 app as base
        cp -r "$AMD64_APP" "${UNIVERSAL_DIR}/"
        UNIVERSAL_APP="${UNIVERSAL_DIR}/$(basename "$AMD64_APP")"
        
        # Create universal binary
        AMD64_BINARY="${AMD64_APP}/Contents/MacOS/$(basename "${AMD64_APP}" .app)"
        ARM64_BINARY="${ARM64_APP}/Contents/MacOS/$(basename "${ARM64_APP}" .app)"
        UNIVERSAL_BINARY="${UNIVERSAL_APP}/Contents/MacOS/$(basename "${UNIVERSAL_APP}" .app)"
        
        if command -v lipo >/dev/null 2>&1; then
            lipo -create -output "${UNIVERSAL_BINARY}" "${AMD64_BINARY}" "${ARM64_BINARY}"
            echo "✓ Created universal macOS binary"
        else
            echo "⚠ lipo not available, universal binary not created"
        fi
    fi
fi

echo ""
echo "Build summary:"
echo "=============="

# Show build results
for dir in "${BUILD_DIR}"/*; do
    if [ -d "$dir" ]; then
        platform=$(basename "$dir")
        echo ""
        echo "${platform}:"
        find "$dir" -type f \( -name "*.exe" -o -name "*.app" -o -perm +111 \) -exec ls -lh {} \; | sed 's/^/  /'
    fi
done

echo ""
echo "All builds completed!"
echo "Cross-platform binaries are in: ${BUILD_DIR}/"
echo "Note: All build outputs are in the build/release directory structure"
echo ""
echo "To distribute:"
echo "  Linux: Use the binaries directly or create packages"
echo "  Windows: Distribute .exe files, optionally create installer"
echo "  macOS: Distribute .app bundles, optionally create .dmg"