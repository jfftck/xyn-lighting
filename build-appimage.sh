#!/bin/bash

# Build AppImage for XynLighting
# Creates a portable Linux application

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
ARCH="x86_64"
BUILD_DIR="build/release/appimage"
APP_DIR="${BUILD_DIR}/${APP_NAME}.AppDir"
OUTPUT_FILE="build/release/${APP_NAME}-${APP_VERSION}-${ARCH}.AppImage"

echo "Building ${APP_NAME} AppImage v${APP_VERSION}..."

# Check if we're on Linux
if [[ "$OSTYPE" != "linux-gnu"* ]]; then
    echo "Error: AppImage can only be built on Linux"
    exit 1
fi

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${APP_DIR}/usr/bin"
mkdir -p "${APP_DIR}/usr/share/applications"
mkdir -p "${APP_DIR}/usr/share/icons/hicolor/256x256/apps"
mkdir -p "${APP_DIR}/usr/share/icons/hicolor/512x512/apps"
mkdir -p "${APP_DIR}/usr/share/icons/hicolor/192x192/apps"

# Build the application
echo "Building application..."
go build -ldflags="-s -w" -o "${APP_DIR}/usr/bin/xynlighting" .

# Copy desktop file
cp appimage/XynLighting.desktop "${APP_DIR}/"
cp appimage/XynLighting.desktop "${APP_DIR}/usr/share/applications/"

# Copy icon (use the 512px web icon as it's the highest resolution PNG)
if [ -f "assets/web/icon-512.png" ]; then
    echo "Using 512px web icon..."
    cp "assets/web/icon-512.png" "${APP_DIR}/xynlighting.png"
    cp "assets/web/icon-512.png" "${APP_DIR}/usr/share/icons/hicolor/512x512/apps/xynlighting.png"
    # Also create 256x256 version for compatibility
    mkdir -p "${APP_DIR}/usr/share/icons/hicolor/256x256/apps"
    if command -v convert &> /dev/null; then
        convert "assets/web/icon-512.png" -resize 256x256 "${APP_DIR}/usr/share/icons/hicolor/256x256/apps/xynlighting.png"
    else
        cp "assets/web/icon-512.png" "${APP_DIR}/usr/share/icons/hicolor/256x256/apps/xynlighting.png"
    fi
elif [ -f "assets/web/icon-192.png" ]; then
    echo "Using 192px web icon..."
    cp "assets/web/icon-192.png" "${APP_DIR}/xynlighting.png"
    cp "assets/web/icon-192.png" "${APP_DIR}/usr/share/icons/hicolor/192x192/apps/xynlighting.png"
else
    echo "Warning: No icon found in assets/web/, creating placeholder"
    # Create a simple placeholder icon
    if command -v convert &> /dev/null; then
        convert -size 256x256 xc:lightblue -pointsize 24 -fill black -gravity center -annotate +0+0 "XL" "${APP_DIR}/xynlighting.png"
    else
        echo "ImageMagick not available, skipping icon creation"
        touch "${APP_DIR}/xynlighting.png"
    fi
    cp "${APP_DIR}/xynlighting.png" "${APP_DIR}/usr/share/icons/hicolor/256x256/apps/xynlighting.png"
fi

# Create AppRun script
cat > "${APP_DIR}/AppRun" << 'EOF'
#!/bin/bash
HERE="$(dirname "$(readlink -f "${0}")")"
export PATH="${HERE}/usr/bin:${PATH}"
export LD_LIBRARY_PATH="${HERE}/usr/lib:${LD_LIBRARY_PATH}"
exec "${HERE}/usr/bin/xynlighting" "$@"
EOF

chmod +x "${APP_DIR}/AppRun"

# Check if appimagetool is available
if ! command -v appimagetool &> /dev/null; then
    echo "appimagetool not found. Installing..."
    
    # Download appimagetool
    wget -O appimagetool "https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-x86_64.AppImage"
    chmod +x appimagetool
    APPIMAGETOOL="./appimagetool"
else
    APPIMAGETOOL="appimagetool"
fi

# Build AppImage
echo "Creating AppImage..."
ARCH=${ARCH} ${APPIMAGETOOL} "${APP_DIR}" "${OUTPUT_FILE}"

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ AppImage created successfully!"
    echo "  File: ${OUTPUT_FILE}"
    echo "  Size: $(du -h "${OUTPUT_FILE}" | cut -f1)"
    echo ""
    echo "To test: ./${OUTPUT_FILE}"
    echo "To install: Move to ~/Applications/ or /opt/"
else
    echo "✗ AppImage creation failed"
    exit 1
fi

# Clean up downloaded appimagetool if we downloaded it
if [ -f "./appimagetool" ]; then
    rm -f "./appimagetool"
fi

# Create checksum
if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${OUTPUT_FILE}" > "${OUTPUT_FILE}.sha256"
    echo "Checksum: ${OUTPUT_FILE}.sha256"
fi

echo "AppImage build complete!"