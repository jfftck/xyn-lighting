# Makefile for Keylight Commander

.PHONY: all debug release clean run test

# Default target
all: release

# Debug build with debug symbols and logging (fast)
debug:
	@echo "Building debug version..."
	@mkdir -p build/debug
	go build -tags debug -gcflags="-N -l" -o build/debug/xynlighting .
	@echo "Debug build complete: build/debug/xynlighting"

# Race detection build (slow)
race:
	@echo "Building race detection version..."
	@mkdir -p build/race
	go build -tags debug -race -gcflags="-N -l" -o build/race/xynlighting .
	@echo "Race build complete: build/race/xynlighting"

# Release build optimized
release:
	@echo "Building release version..."
	@mkdir -p build/release
	go build -ldflags="-s -w" -o build/release/xynlighting .
	@echo "Release build complete: build/release/xynlighting"

# Build both versions
both: debug release

# Build all versions including race
all: debug release race

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f xynlighting xynlighting-debug xynlighting-race
	rm -f keylight-commander keylight-commander-debug keylight-commander-race
	rm -rf build/ dist/
	rm -f *.AppImage *.AppImage.sha256
	rm -f *.tar.gz *.dmg
	@echo "Clean complete"

# Run debug version
run-debug: debug
	./build/debug/xynlighting

# Run race detection version
run-race: race
	./build/race/xynlighting

# Run release version
run: release
	./build/release/xynlighting

# Run tests
test:
	go test ./...

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Check for common issues
check: fmt vet test

# Install dependencies
deps:
	go mod tidy
	go mod download

# Cross-platform builds
build-all:
	@echo "Building for all platforms..."
	chmod +x build-all.sh
	./build-all.sh

build-windows:
	@echo "Building for Windows..."
	chmod +x build-windows.sh
	./build-windows.sh

build-macos:
	@echo "Building for macOS..."
	chmod +x build-macos.sh
	./build-macos.sh

# Linux packaging
appimage:
	@echo "Building AppImage..."
	chmod +x build-appimage.sh
	./build-appimage.sh

package-linux:
	@echo "Building Linux portable package..."
	chmod +x package-linux.sh
	./package-linux.sh

# Complete packaging
package-all:
	@echo "Packaging for all platforms..."
	chmod +x package-all.sh
	./package-all.sh

# Install AppImage dependencies
appimage-deps:
	@echo "Installing AppImage dependencies..."
	@if ! command -v appimagetool >/dev/null 2>&1; then \
		echo "Installing appimagetool..."; \
		wget -O /tmp/appimagetool "https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-x86_64.AppImage"; \
		chmod +x /tmp/appimagetool; \
		sudo mv /tmp/appimagetool /usr/local/bin/appimagetool; \
	fi