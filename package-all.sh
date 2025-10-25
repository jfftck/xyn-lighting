#!/bin/bash

# Complete packaging script for XynLighting
# Builds and packages for all supported platforms

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
DIST_DIR="dist"

echo "Packaging ${APP_NAME} v${APP_VERSION} for all platforms..."
echo "============================================================"

# Clean distribution directory
rm -rf "${DIST_DIR}"
mkdir -p "${DIST_DIR}"

# Make all scripts executable
chmod +x build-all.sh build-windows.sh build-macos.sh build-appimage.sh package-linux.sh

echo ""
echo "1. Building cross-platform binaries..."
echo "======================================"
./build-all.sh

echo ""
echo "2. Creating Linux packages..."
echo "============================="

# Linux portable package
echo "Creating Linux portable package..."
./package-linux.sh
if [ -f "build/XynLighting-${APP_VERSION}-linux-x86_64.tar.gz" ]; then
    cp "build/XynLighting-${APP_VERSION}-linux-x86_64.tar.gz" "${DIST_DIR}/"
    echo "✓ Linux portable package created"
fi

# Linux AppImage (only on Linux)
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    echo "Creating Linux AppImage..."
    ./build-appimage.sh
    if [ -f "build/release/${APP_NAME}-${APP_VERSION}-x86_64.AppImage" ]; then
        cp "build/release/${APP_NAME}-${APP_VERSION}-x86_64.AppImage" "${DIST_DIR}/"
        if [ -f "build/release/${APP_NAME}-${APP_VERSION}-x86_64.AppImage.sha256" ]; then
            cp "build/release/${APP_NAME}-${APP_VERSION}-x86_64.AppImage.sha256" "${DIST_DIR}/"
        fi
        echo "✓ Linux AppImage created"
    fi
else
    echo "⚠ Skipping AppImage (not on Linux)"
fi

echo ""
echo "3. Creating Windows packages..."
echo "=============================="
./build-windows.sh
if [ -d "build/windows" ]; then
    cd build
    tar -czf "../${DIST_DIR}/XynLighting-${APP_VERSION}-windows.tar.gz" windows/
    cd ..
    echo "✓ Windows package created"
fi

echo ""
echo "4. Creating macOS packages..."
echo "============================"
if [[ "$OSTYPE" == "darwin"* ]]; then
    ./build-macos.sh
    if [ -f "build/macos/${APP_NAME}-${APP_VERSION}-macOS.dmg" ]; then
        cp "build/macos/${APP_NAME}-${APP_VERSION}-macOS.dmg" "${DIST_DIR}/"
        echo "✓ macOS DMG created"
    fi
    if [ -d "build/macos/${APP_NAME}.app" ]; then
        cd build/macos
        tar -czf "../../${DIST_DIR}/XynLighting-${APP_VERSION}-macOS-app.tar.gz" "${APP_NAME}.app"
        cd ../..
        echo "✓ macOS app bundle created"
    fi
else
    echo "⚠ Skipping macOS app bundle and DMG (not on macOS)"
    # Still create the binaries
    if [ -f "build/releases/XynLighting-${APP_VERSION}-darwin-amd64" ]; then
        cp "build/releases/XynLighting-${APP_VERSION}-darwin-amd64" "${DIST_DIR}/"
        cp "build/releases/XynLighting-${APP_VERSION}-darwin-arm64" "${DIST_DIR}/"
        echo "✓ macOS binaries copied"
    fi
fi

echo ""
echo "5. Copying standalone binaries..."
echo "================================"
if [ -d "build/releases" ]; then
    cp build/releases/* "${DIST_DIR}/" 2>/dev/null || true
    echo "✓ Standalone binaries copied"
fi

echo ""
echo "6. Creating checksums..."
echo "======================="
cd "${DIST_DIR}"
if command -v sha256sum >/dev/null 2>&1; then
    sha256sum * > checksums.sha256 2>/dev/null || true
    echo "✓ SHA256 checksums created"
elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 * > checksums.sha256 2>/dev/null || true
    echo "✓ SHA256 checksums created (shasum)"
fi
cd ..

echo ""
echo "Packaging Summary"
echo "================="
echo "Distribution directory: ${DIST_DIR}/"
echo ""
ls -lh "${DIST_DIR}/"

echo ""
echo "Total size: $(du -sh "${DIST_DIR}" | cut -f1)"
echo ""
echo "🎉 All packages created successfully!"
echo ""
echo "Platform-specific packages:"
echo "  Linux:   *.tar.gz, *.AppImage"
echo "  Windows: *-windows.tar.gz"
echo "  macOS:   *.dmg, *-macOS-app.tar.gz"
echo ""
echo "Standalone binaries available for all platforms."