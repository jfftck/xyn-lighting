#!/bin/bash

# Simple Linux packaging script for XynLighting
# Creates a portable directory structure

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
PACKAGE_DIR="build/release/linux-portable"

echo "Creating Linux portable package for ${APP_NAME}..."

# Clean and create package directory
rm -rf "${PACKAGE_DIR}"
mkdir -p "${PACKAGE_DIR}"

# Build the application
echo "Building application..."
go build -ldflags="-s -w" -o "${PACKAGE_DIR}/xynlighting" .

# Copy assets
mkdir -p "${PACKAGE_DIR}/assets"
if [ -d "assets" ]; then
    cp -r assets/* "${PACKAGE_DIR}/assets/"
fi

# Create desktop file
cat > "${PACKAGE_DIR}/XynLighting.desktop" << EOF
[Desktop Entry]
Type=Application
Name=XynLighting
Comment=Control Elgato Key Lights
Exec=./xynlighting
Icon=./assets/web/icon-512.png
StartupNotify=true
NoDisplay=false
Categories=Utility;Settings;
Keywords=keylight;elgato;lighting;control;
Path=${PWD}/${PACKAGE_DIR}
EOF

# Create run script
cat > "${PACKAGE_DIR}/run.sh" << 'EOF'
#!/bin/bash
# XynLighting Launcher
cd "$(dirname "$0")"
./xynlighting "$@"
EOF

chmod +x "${PACKAGE_DIR}/run.sh"
chmod +x "${PACKAGE_DIR}/xynlighting"

# Create README
cat > "${PACKAGE_DIR}/README.txt" << EOF
XynLighting v${APP_VERSION}
===========================

A modern application for controlling Elgato Key Lights.

To run:
1. Double-click 'run.sh' or
2. Run './xynlighting' from terminal

To install system-wide:
1. Copy XynLighting.desktop to ~/.local/share/applications/
2. Update the Exec and Icon paths in the desktop file to absolute paths

Requirements:
- Linux x86_64
- Network access to Key Lights

For support, visit: https://github.com/tackettfam/xynlighting
EOF

# Create archive
echo "Creating archive..."
cd build/release
tar -czf "../${APP_NAME}-${APP_VERSION}-linux-x86_64.tar.gz" linux-portable/
cd ../..

echo "Linux package created:"
echo "  Directory: ${PACKAGE_DIR}"
echo "  Archive: build/${APP_NAME}-${APP_VERSION}-linux-x86_64.tar.gz"
echo "  Size: $(du -h "build/${APP_NAME}-${APP_VERSION}-linux-x86_64.tar.gz" | cut -f1)"
echo ""
echo "To test: cd ${PACKAGE_DIR} && ./run.sh"