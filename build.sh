#!/bin/bash

# Build script for Keylight Commander

set -e

# Default to release build
BUILD_TYPE=${1:-release}

case $BUILD_TYPE in
    debug)
        echo "Building debug version (with debug symbols and logging)..."
        mkdir -p build/release/debug
        go build -tags debug -gcflags="-N -l" -o build/release/debug/xynlighting .
        echo "Debug build complete: build/release/debug/xynlighting"
        ;;
    race)
        echo "Building race detection version (slow)..."
        mkdir -p build/release/race
        go build -tags debug -race -gcflags="-N -l" -o build/release/race/xynlighting .
        echo "Race build complete: build/release/race/xynlighting"
        ;;
    release)
        echo "Building release version..."
        mkdir -p build/release
        go build -ldflags="-s -w" -o build/release/xynlighting .
        echo "Release build complete: build/release/xynlighting"
        ;;
    all)
        echo "Building all versions..."
        mkdir -p build/release/debug build/release
        go build -tags debug -gcflags="-N -l" -o build/release/debug/xynlighting .
        go build -ldflags="-s -w" -o build/release/xynlighting .
        echo "All builds complete!"
        echo "  Debug: build/release/debug/xynlighting"
        echo "  Release: build/release/xynlighting"
        ;;
    *)
        echo "Usage: $0 [debug|race|release|all]"
        echo "  debug   - Debug build with symbols → build/release/debug/"
        echo "  race    - Race detection build → build/release/race/"
        echo "  release - Optimized release build → build/release/ (default)"
        echo "  all     - Build debug and release"
        exit 1
        ;;
esac