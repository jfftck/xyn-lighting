#!/bin/bash

# Windows build script for XynLighting
# Creates Windows executable with proper metadata

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/windows"

echo "Building ${APP_NAME} for Windows..."

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Build flags for Windows
LDFLAGS="-s -w -H=windowsgui"

# Build for Windows AMD64
echo "Building Windows AMD64..."
GOOS=windows GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${BUILD_DIR}/xynlighting-amd64.exe" .

# Build for Windows ARM64
echo "Building Windows ARM64..."
GOOS=windows GOARCH=arm64 go build -ldflags="${LDFLAGS}" -o "${BUILD_DIR}/xynlighting-arm64.exe" .

# Copy assets
if [ -d "assets" ]; then
    cp -r assets "${BUILD_DIR}/"
fi

# Create Windows installer script (optional)
cat > "${BUILD_DIR}/install.bat" << 'EOF'
@echo off
echo Installing XynLighting...

REM Create application directory
if not exist "%LOCALAPPDATA%\XynLighting" mkdir "%LOCALAPPDATA%\XynLighting"

REM Copy files
copy /Y xynlighting-amd64.exe "%LOCALAPPDATA%\XynLighting\xynlighting.exe"
if exist assets xcopy /E /I /Y assets "%LOCALAPPDATA%\XynLighting\assets"

REM Create desktop shortcut (requires additional tools)
echo Installation complete!
echo XynLighting installed to: %LOCALAPPDATA%\XynLighting
pause
EOF

# Create README for Windows
cat > "${BUILD_DIR}/README.txt" << EOF
XynLighting v${APP_VERSION} - Windows
====================================

Files:
- xynlighting-amd64.exe  - For Intel/AMD 64-bit systems
- xynlighting-arm64.exe  - For ARM64 systems (Surface Pro X, etc.)
- assets/                - Application resources
- install.bat            - Optional installer script

To run:
1. Double-click the appropriate .exe file for your system
2. Or run from command line: xynlighting-amd64.exe

System Requirements:
- Windows 10 or later
- Network access to Key Lights

For support: https://github.com/tackettfam/xynlighting
EOF

echo ""
echo "Windows build completed!"
echo "Files created in: ${BUILD_DIR}/"
ls -lh "${BUILD_DIR}/"