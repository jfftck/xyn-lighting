#!/bin/bash

# macOS build script for XynLighting
# Creates macOS app bundle

set -e

APP_NAME="XynLighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/macos"
APP_BUNDLE="${BUILD_DIR}/${APP_NAME}.app"

echo "Building ${APP_NAME} for macOS..."

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Build for macOS
echo "Building macOS AMD64..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "${BUILD_DIR}/xynlighting-amd64" .

echo "Building macOS ARM64..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "${BUILD_DIR}/xynlighting-arm64" .

# Create universal binary
echo "Creating universal binary..."
lipo -create -output "${BUILD_DIR}/xynlighting-universal" "${BUILD_DIR}/xynlighting-amd64" "${BUILD_DIR}/xynlighting-arm64" 2>/dev/null || {
    echo "lipo not available, using AMD64 binary only"
    cp "${BUILD_DIR}/xynlighting-amd64" "${BUILD_DIR}/xynlighting-universal"
}

# Create app bundle structure
echo "Creating app bundle..."
mkdir -p "${APP_BUNDLE}/Contents/MacOS"
mkdir -p "${APP_BUNDLE}/Contents/Resources"

# Copy binary
cp "${BUILD_DIR}/xynlighting-universal" "${APP_BUNDLE}/Contents/MacOS/xynlighting"
chmod +x "${APP_BUNDLE}/Contents/MacOS/xynlighting"

# Copy icon if available
if [ -f "assets/macos/AppIcon.icns" ]; then
    cp "assets/macos/AppIcon.icns" "${APP_BUNDLE}/Contents/Resources/"
elif [ -f "assets/web/icon-512.png" ]; then
    # Convert PNG to ICNS if possible
    if command -v sips >/dev/null 2>&1; then
        sips -s format icns "assets/web/icon-512.png" --out "${APP_BUNDLE}/Contents/Resources/AppIcon.icns"
    else
        echo "Warning: sips not available, copying PNG as icon"
        cp "assets/web/icon-512.png" "${APP_BUNDLE}/Contents/Resources/AppIcon.png"
    fi
fi

# Copy assets
if [ -d "assets" ]; then
    cp -r assets "${APP_BUNDLE}/Contents/Resources/"
fi

# Create Info.plist
cat > "${APP_BUNDLE}/Contents/Info.plist" << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleExecutable</key>
    <string>xynlighting</string>
    <key>CFBundleIdentifier</key>
    <string>com.tackettfam.xynlighting</string>
    <key>CFBundleName</key>
    <string>${APP_NAME}</string>
    <key>CFBundleDisplayName</key>
    <string>${APP_NAME}</string>
    <key>CFBundleVersion</key>
    <string>${APP_VERSION}</string>
    <key>CFBundleShortVersionString</key>
    <string>${APP_VERSION}</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleSignature</key>
    <string>XYNL</string>
    <key>CFBundleIconFile</key>
    <string>AppIcon</string>
    <key>LSMinimumSystemVersion</key>
    <string>10.15</string>
    <key>NSHighResolutionCapable</key>
    <true/>
    <key>LSUIElement</key>
    <false/>
    <key>NSAppTransportSecurity</key>
    <dict>
        <key>NSAllowsLocalNetworking</key>
        <true/>
    </dict>
</dict>
</plist>
EOF

# Create DMG if hdiutil is available
if command -v hdiutil >/dev/null 2>&1; then
    echo "Creating DMG..."
    DMG_NAME="${APP_NAME}-${APP_VERSION}-macOS.dmg"
    hdiutil create -volname "${APP_NAME}" -srcfolder "${APP_BUNDLE}" -ov -format UDZO "${BUILD_DIR}/${DMG_NAME}"
    echo "✓ Created: ${DMG_NAME}"
fi

# Clean up intermediate files
rm -f "${BUILD_DIR}/xynlighting-amd64" "${BUILD_DIR}/xynlighting-arm64" "${BUILD_DIR}/xynlighting-universal"

echo ""
echo "macOS build completed!"
echo "App bundle: ${APP_BUNDLE}"
if [ -f "${BUILD_DIR}/${DMG_NAME}" ]; then
    echo "DMG: ${BUILD_DIR}/${DMG_NAME}"
fi
ls -lh "${BUILD_DIR}/"