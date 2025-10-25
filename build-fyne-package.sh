#!/bin/bash

# Build script using fyne package command (no Docker required)
# Creates proper Fyne packages for the current platform

set -e

APP_NAME="XynLighting"
APP_ID="com.tackettfam.xynlighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/fyne-package"

echo "Building ${APP_NAME} v${APP_VERSION} using fyne package..."

# Check if fyne command is available
FYNE_CMD="fyne"
if ! command -v fyne >/dev/null 2>&1; then
    echo "Installing fyne command..."
    go install fyne.io/tools/cmd/fyne@latest
    FYNE_CMD="$(go env GOPATH)/bin/fyne"
fi

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Get current platform
CURRENT_OS=$(go env GOOS)
CURRENT_ARCH=$(go env GOARCH)

echo "Building for current platform: ${CURRENT_OS}/${CURRENT_ARCH}"

# Build the application first
echo "Building application binary..."
go build -ldflags="-s -w" -o "${BUILD_DIR}/app-binary" .

# Create icon if it doesn't exist
if [ ! -f "Icon.png" ]; then
    echo "Creating placeholder icon..."
    # Create a simple colored square as PNG using ImageMagick if available
    if command -v convert >/dev/null 2>&1; then
        convert -size 512x512 xc:'#4A90E2' -fill white -gravity center -pointsize 200 -annotate +0+0 'XL' Icon.png
    else
        echo "⚠ No Icon.png found and ImageMagick not available for creating placeholder"
        echo "  The build will continue but may use a default icon"
    fi
fi

# Package based on current platform
case ${CURRENT_OS} in
    "linux")
        echo "Creating Linux package..."
        cd "${BUILD_DIR}"
        ${FYNE_CMD} package --target linux --name "${APP_NAME}" --appID "${APP_ID}" --appVersion "${APP_VERSION}" --sourceDir ..
        cd - >/dev/null
        
        # Also create a simple tarball
        if [ -f "${BUILD_DIR}/${APP_NAME}" ]; then
            echo "Creating tarball distribution..."
            cd "${BUILD_DIR}"
            tar -czf "${APP_NAME}-${APP_VERSION}-linux-${CURRENT_ARCH}.tar.gz" "${APP_NAME}"
            cd - >/dev/null
        fi
        ;;
        
    "darwin")
        echo "Creating macOS app bundle..."
        cd "${BUILD_DIR}"
        ${FYNE_CMD} package --target darwin --name "${APP_NAME}" --appID "${APP_ID}" --appVersion "${APP_VERSION}" --sourceDir ..
        cd - >/dev/null
        
        # Create DMG if hdiutil is available
        if command -v hdiutil >/dev/null 2>&1 && [ -d "${BUILD_DIR}/${APP_NAME}.app" ]; then
            echo "Creating DMG..."
            hdiutil create -volname "${APP_NAME}" -srcfolder "${BUILD_DIR}/${APP_NAME}.app" -ov -format UDZO "${BUILD_DIR}/${APP_NAME}-${APP_VERSION}-macOS.dmg"
        fi
        ;;
        
    "windows")
        echo "Creating Windows executable..."
        cd "${BUILD_DIR}"
        ${FYNE_CMD} package --target windows --name "${APP_NAME}" --appID "${APP_ID}" --appVersion "${APP_VERSION}" --sourceDir ..
        cd - >/dev/null
        
        # Create zip file
        if [ -f "${BUILD_DIR}/${APP_NAME}.exe" ]; then
            echo "Creating zip distribution..."
            cd "${BUILD_DIR}"
            if command -v zip >/dev/null 2>&1; then
                zip "${APP_NAME}-${APP_VERSION}-windows-${CURRENT_ARCH}.zip" "${APP_NAME}.exe"
            else
                tar -czf "${APP_NAME}-${APP_VERSION}-windows-${CURRENT_ARCH}.tar.gz" "${APP_NAME}.exe"
            fi
            cd - >/dev/null
        fi
        ;;
        
    *)
        echo "Creating generic package for ${CURRENT_OS}..."
        ${FYNE_CMD} package -name "${APP_NAME}" -appID "${APP_ID}" -appVersion "${APP_VERSION}" -sourceDir . -o "${BUILD_DIR}/"
        ;;
esac

# Clean up temporary binary
rm -f "${BUILD_DIR}/app-binary"

echo ""
echo "Package creation completed!"
echo "=========================="
ls -lh "${BUILD_DIR}/"

echo ""
echo "✓ Native Fyne package created for ${CURRENT_OS}/${CURRENT_ARCH}"
echo "✓ All Fyne features should work properly (system tray, native dialogs, etc.)"
echo ""
echo "To build for other platforms:"
echo "  1. Use fyne-cross with Docker (recommended for distribution)"
echo "  2. Build on each target platform using this script"
echo "  3. Use native cross-compilation (limited functionality)"