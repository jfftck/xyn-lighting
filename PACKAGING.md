# XynLighting Packaging Guide

This document describes how to build and package XynLighting for all supported platforms.

## Quick Start

```bash
# Build for all platforms
make build-all

# Package everything
make package-all

# Platform-specific builds
make build-windows    # Windows binaries + installer
make build-macos      # macOS app bundle + DMG
make appimage         # Linux AppImage
make package-linux    # Linux portable package

# Clean all build artifacts
make clean
```

## Build Targets

### Basic Builds
- `make release` - Optimized release build (2-3s)
- `make debug` - Debug build with logging (3-4s)  
- `make race` - Race detection build (4+ minutes)

### Cross-Platform Builds
- `make build-all` - Build for all supported platforms
- `make build-windows` - Windows executables + installer
- `make build-macos` - macOS app bundle + DMG (macOS only)

### Linux Packaging
- `make package-linux` - Portable Linux package (.tar.gz)
- `make appimage` - Linux AppImage (single executable)

### Complete Packaging
- `make package-all` - Build and package for all platforms

## Linux Packaging

### Portable Package
The portable package includes:
- `xynlighting` - Main executable
- `assets/` - Application icons and resources
- `run.sh` - Launcher script
- `XynLighting.desktop` - Desktop entry file
- `README.txt` - User instructions

**Output**: `build/XynLighting-1.0.0-linux-x86_64.tar.gz`

### AppImage
AppImage creates a single executable file that runs on most Linux distributions.

**Requirements**:
- `appimagetool` (automatically downloaded if not found)
- ImageMagick `convert` (optional, for icon resizing)

**Output**: `XynLighting-1.0.0-x86_64.AppImage`

## Icons

Icons are sourced from `./assets/` directory:
- **Primary**: `assets/web/icon-512.png` (512x512 PNG)
- **Fallback**: `assets/web/icon-192.png` (192x192 PNG)
- **Desktop**: Multiple sizes generated for system integration

## File Structure

```
go/
├── build-appimage.sh      # AppImage build script
├── package-linux.sh       # Portable package script
├── appimage/
│   ├── XynLighting.desktop # Desktop entry template
│   └── (icons copied here)
├── build/                  # Build output directory
│   ├── linux-portable/     # Portable package contents
│   └── appimage/           # AppImage build directory
└── assets/                 # Application icons
    └── web/
        ├── icon-512.png    # Primary icon
        └── icon-192.png    # Fallback icon
```

## Distribution

### Linux
**Portable Package:**
1. Extract `XynLighting-1.0.0-linux-x86_64.tar.gz`
2. Run `./run.sh` or `./xynlighting`
3. Optional: Install desktop file to `~/.local/share/applications/`

**AppImage:**
1. Download `XynLighting-1.0.0-x86_64.AppImage`
2. Make executable: `chmod +x XynLighting-*.AppImage`
3. Run: `./XynLighting-*.AppImage`
4. Optional: Integrate with system using AppImageLauncher

### Windows
1. Extract `XynLighting-1.0.0-windows.tar.gz`
2. Run appropriate executable for your architecture
3. Optional: Run `install.bat` for system integration

### macOS
**DMG (macOS only):**
1. Download `XynLighting-1.0.0-macOS.dmg`
2. Mount and drag to Applications folder

**App Bundle:**
1. Extract `XynLighting-1.0.0-macOS-app.tar.gz`
2. Move `XynLighting.app` to Applications folder

## Troubleshooting

### AppImage Build Issues
- **appimagetool not found**: Run `make appimage-deps` to install
- **Icon missing**: Ensure `assets/web/icon-512.png` exists
- **Permission denied**: Run `chmod +x build-appimage.sh`

### Package Issues
- **Large file size**: Normal for Go binaries with GUI (~12MB)
- **Missing assets**: Ensure `assets/` directory is present
- **Desktop integration**: Copy `.desktop` file to applications directory

## Development

For development builds with logging:
```bash
make debug           # Build with debug symbols and logging
./xynlighting-debug  # Run debug version
```

For race condition testing:
```bash
make race           # Build with race detection (slow)
./xynlighting-race  # Run race detection version
```