#!/bin/bash

# Clean up all build artifacts and ensure builds only go to build/release

set -e

echo "Cleaning up build artifacts..."

# Remove build artifacts from source directory
echo "Removing build artifacts from source directory..."
rm -f xynlighting
rm -f test-build
rm -f build.log
rm -f *.AppImage
rm -f *.AppImage.sha256
rm -rf appimage/
rm -rf fyne-cross/

# Clean up old build directories that don't follow the build/release pattern
echo "Cleaning up old build directories..."
rm -rf build/appimage/
rm -rf build/fyne-package/
rm -rf build/native-cross/
rm -rf build/debug/

# Keep only build/release directory
echo "Preserving build/release directory structure..."
if [ -d "build/release" ]; then
    echo "✓ build/release directory exists"
else
    mkdir -p build/release
    echo "✓ Created build/release directory"
fi

echo ""
echo "Cleanup completed!"
echo "All future builds will be created in build/release/ subdirectories only."
echo ""
echo "Current build/release structure:"
if [ -d "build/release" ]; then
    ls -la build/release/ 2>/dev/null || echo "  (empty)"
else
    echo "  (directory will be created on first build)"
fi