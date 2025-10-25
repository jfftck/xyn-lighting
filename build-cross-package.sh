#!/bin/bash

# Cross-platform build and package script using fyne-cross
# Creates distributable packages for each platform

set -e

APP_NAME="XynLighting"
APP_ID="com.tackettfam.xynlighting"
APP_VERSION="1.0.0"
BUILD_DIR="build/release/packages"

echo "Building and packaging ${APP_NAME} v${APP_VERSION}..."

# Check dependencies
if ! command -v fyne-cross >/dev/null 2>&1; then
    echo "Error: fyne-cross is not installed"
    echo "Install it with: go install github.com/fyne-io/fyne-cross@latest"
    exit 1
fi

if ! docker info >/dev/null 2>&1; then
    echo "Error: Docker is not running. Please start Docker and try again"
    exit 1
fi

# Clean and create build directory
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Function to create a distributable package
create_package() {
    local platform=$1
    local arch=$2
    local build_dir="${BUILD_DIR}/${platform}-${arch}"
    
    echo ""
    echo "Building and packaging ${platform}/${arch}..."
    
    # Build with fyne-cross
    if ! fyne-cross ${platform} -arch=${arch} -app-id="${APP_ID}" -app-version="${APP_VERSION}" -output="${build_dir}/${APP_NAME}" .; then
        echo "✗ Build failed for ${platform}/${arch}"
        return 1
    fi
    
    # Create platform-specific packages
    case ${platform} in
        "linux")
            create_linux_package "${build_dir}" "${arch}"
            ;;
        "windows")
            create_windows_package "${build_dir}" "${arch}"
            ;;
        "darwin")
            create_macos_package "${build_dir}" "${arch}"
            ;;
    esac
}

create_linux_package() {
    local build_dir=$1
    local arch=$2
    local package_dir="${build_dir}/package"
    
    mkdir -p "${package_dir}"
    
    # Copy binary
    cp "${build_dir}/${APP_NAME}" "${package_dir}/"
    
    # Create desktop file
    cat > "${package_dir}/${APP_NAME}.desktop" << EOF
[Desktop Entry]
Name=${APP_NAME}
Comment=Control Elgato Key Lights
Exec=./${APP_NAME}
Icon=${APP_NAME}
Terminal=false
Type=Application
Categories=Utility;
EOF
    
    # Create install script
    cat > "${package_dir}/install.sh" << EOF
#!/bin/bash
echo "Installing ${APP_NAME}..."
mkdir -p ~/.local/bin
mkdir -p ~/.local/share/applications
cp ${APP_NAME} ~/.local/bin/
cp ${APP_NAME}.desktop ~/.local/share/applications/
chmod +x ~/.local/bin/${APP_NAME}
echo "Installation complete! You can now run '${APP_NAME}' from the command line."
EOF
    chmod +x "${package_dir}/install.sh"
    
    # Create tarball
    cd "${build_dir}"
    tar -czf "${APP_NAME}-${APP_VERSION}-linux-${arch}.tar.gz" -C package .
    cd - >/dev/null
    
    echo "✓ Created: ${APP_NAME}-${APP_VERSION}-linux-${arch}.tar.gz"
}

create_windows_package() {
    local build_dir=$1
    local arch=$2
    local package_dir="${build_dir}/package"
    
    mkdir -p "${package_dir}"
    
    # Copy executable
    cp "${build_dir}/${APP_NAME}.exe" "${package_dir}/"
    
    # Create README
    cat > "${package_dir}/README.txt" << EOF
${APP_NAME} v${APP_VERSION} - Windows ${arch}
==========================================

To run: Double-click ${APP_NAME}.exe

System Requirements:
- Windows 10 or later
- Network access to Elgato Key Lights

For support and updates:
https://github.com/tackettfam/xynlighting
EOF
    
    # Create zip file
    cd "${build_dir}"
    if command -v zip >/dev/null 2>&1; then
        zip -r "${APP_NAME}-${APP_VERSION}-windows-${arch}.zip" package/
    else
        # Fallback to tar if zip is not available
        tar -czf "${APP_NAME}-${APP_VERSION}-windows-${arch}.tar.gz" -C package .
    fi
    cd - >/dev/null
    
    echo "✓ Created: ${APP_NAME}-${APP_VERSION}-windows-${arch}.(zip|tar.gz)"
}

create_macos_package() {
    local build_dir=$1
    local arch=$2
    local app_bundle=$(find "${build_dir}" -name "*.app" -type d | head -1)
    
    if [ -z "$app_bundle" ]; then
        echo "✗ No .app bundle found for macOS ${arch}"
        return 1
    fi
    
    # Create DMG if hdiutil is available (macOS only)
    if command -v hdiutil >/dev/null 2>&1; then
        local dmg_name="${APP_NAME}-${APP_VERSION}-macOS-${arch}.dmg"
        hdiutil create -volname "${APP_NAME}" -srcfolder "${app_bundle}" -ov -format UDZO "${build_dir}/${dmg_name}"
        echo "✓ Created: ${dmg_name}"
    else
        # Create zip file as fallback
        cd "${build_dir}"
        if command -v zip >/dev/null 2>&1; then
            zip -r "${APP_NAME}-${APP_VERSION}-macOS-${arch}.zip" "$(basename "$app_bundle")"
        else
            tar -czf "${APP_NAME}-${APP_VERSION}-macOS-${arch}.tar.gz" "$(basename "$app_bundle")"
        fi
        cd - >/dev/null
        echo "✓ Created: ${APP_NAME}-${APP_VERSION}-macOS-${arch}.(zip|tar.gz)"
    fi
}

# Build and package for common platforms
create_package "linux" "amd64"
create_package "windows" "amd64"
create_package "darwin" "amd64"

# Optional: Build for additional architectures
if [ "$1" = "--all-arch" ]; then
    echo ""
    echo "Building additional architectures..."
    create_package "linux" "arm64"
    create_package "windows" "arm64"
    create_package "darwin" "arm64"
fi

echo ""
echo "Packaging completed!"
echo "==================="
echo "Distributable packages created in: ${BUILD_DIR}/"
echo "Note: All build outputs are in the build/release directory structure"
echo ""

# Show final packages
find "${BUILD_DIR}" -name "*.tar.gz" -o -name "*.zip" -o -name "*.dmg" | while read -r file; do
    echo "📦 $(basename "$file") ($(du -h "$file" | cut -f1))"
done

echo ""
echo "Usage:"
echo "  Linux: Extract .tar.gz and run install.sh"
echo "  Windows: Extract .zip and run .exe"
echo "  macOS: Mount .dmg and drag app to Applications, or extract .zip/.tar.gz"