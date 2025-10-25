# Cross-Platform Building with fyne-cross

This document explains how to build XynLighting for multiple platforms using fyne-cross.

## Overview

fyne-cross is a tool that uses Docker containers to cross-compile Fyne applications for different operating systems and architectures without needing to install platform-specific toolchains.

## Prerequisites

1. **Go** (1.21 or later)
2. **Docker** (running)
3. **fyne-cross** tool

## Quick Setup

Run the setup script to install dependencies and verify your environment:

```bash
./setup-cross-build.sh
```

This script will:
- Check Go and Docker installation
- Install fyne-cross
- Optionally pre-pull Docker images
- Verify everything is working

## Build Scripts

### 1. Simple Cross-Platform Build

For the most common platforms (Linux, Windows, macOS on AMD64):

```bash
./build-cross-simple.sh
```

**Output**: Binaries in `build/release/cross-platform-simple/`

### 2. Full Cross-Platform Build

For all supported platforms and architectures:

```bash
./build-cross.sh
```

**Platforms built**:
- Linux: AMD64, ARM64
- Windows: AMD64, ARM64
- macOS: AMD64, ARM64 (plus universal binary)

**Output**: Binaries in `build/release/cross-platform/`

### 3. Build with Packaging

Creates distributable packages for each platform:

```bash
./build-cross-package.sh
```

For additional architectures:
```bash
./build-cross-package.sh --all-arch
```

**Output**: 
- Linux: `.tar.gz` with install script
- Windows: `.zip` with executable and README
- macOS: `.dmg` (on macOS) or `.zip`

## Manual Building

You can also use fyne-cross directly:

```bash
# Linux
fyne-cross linux -arch=amd64 -app-id=com.tackettfam.xynlighting .

# Windows
fyne-cross windows -arch=amd64 -app-id=com.tackettfam.xynlighting .

# macOS
fyne-cross darwin -arch=amd64 -app-id=com.tackettfam.xynlighting .
```

## Supported Platforms

| Platform | Architecture | Status | Notes |
|----------|-------------|--------|-------|
| Linux    | AMD64       | ✅     | Primary target |
| Linux    | ARM64       | ✅     | Raspberry Pi, etc. |
| Windows  | AMD64       | ✅     | Windows 10+ |
| Windows  | ARM64       | ✅     | Surface Pro X, etc. |
| macOS    | AMD64       | ✅     | Intel Macs |
| macOS    | ARM64       | ✅     | Apple Silicon |

## Build Artifacts

### Linux
- Executable binary
- Desktop file for system integration
- Install script for easy setup

### Windows
- `.exe` executable with Windows GUI subsystem
- README with system requirements
- Optional installer script

### macOS
- `.app` bundle with proper metadata
- Universal binary (combines AMD64 + ARM64)
- Optional `.dmg` disk image

## Troubleshooting

### Docker Issues

**Docker not running**:
```bash
# macOS/Windows: Start Docker Desktop
# Linux:
sudo systemctl start docker
```

**Permission denied**:
```bash
# Linux: Add user to docker group
sudo usermod -aG docker $USER
# Then log out and back in
```

### fyne-cross Issues

**Command not found**:
```bash
# Make sure Go bin is in PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

**Build failures**:
- Check Docker has enough disk space
- Try pulling images manually: `docker pull fyneio/fyne-cross:linux-amd64`
- Clear Docker cache: `docker system prune`

### Platform-Specific Issues

**macOS signing**:
- Binaries are unsigned by default
- For distribution, you'll need Apple Developer account
- Users may need to allow in System Preferences > Security

**Windows antivirus**:
- Some antivirus software may flag Go binaries
- Add build directory to antivirus exclusions during development

## Advanced Configuration

### Custom App Metadata

Edit the build scripts to customize:
- App ID: `com.tackettfam.xynlighting`
- Version: `1.0.0`
- Icons and resources

### Build Flags

Common fyne-cross flags:
- `-app-id`: Bundle identifier
- `-app-version`: Version string
- `-icon`: Custom icon file
- `-metadata`: Additional metadata
- `-tags`: Go build tags

### Docker Images

fyne-cross uses these Docker images:
- `fyneio/fyne-cross:linux-amd64`
- `fyneio/fyne-cross:windows-amd64`
- `fyneio/fyne-cross:darwin-amd64`

## Build Directory Structure

All build outputs are organized under `build/release/` to keep them separate from source code:

```
build/release/
├── cross-platform-simple/    # Simple cross-platform builds
├── cross-platform/          # Full cross-platform builds  
├── packages/                 # Distributable packages
├── macos/                   # macOS-specific builds
├── windows/                 # Windows-specific builds
├── appimage/               # Linux AppImage builds
└── native-cross/           # Native Go cross-compilation
```

## Distribution

### Linux
- Distribute `.tar.gz` files from `build/release/packages/`
- Users run `install.sh` for system integration
- Consider creating `.deb`/`.rpm` packages for specific distros

### Windows
- Distribute `.zip` files with `.exe` from `build/release/packages/`
- Consider creating MSI installer for enterprise deployment
- Code signing recommended for wider distribution

### macOS
- Distribute `.dmg` disk images from `build/release/packages/`
- Code signing and notarization required for Gatekeeper
- Consider Mac App Store distribution

## Resources

- [fyne-cross documentation](https://github.com/fyne-io/fyne-cross)
- [Fyne packaging guide](https://docs.fyne.io/started/packaging)
- [Docker installation](https://docs.docker.com/get-docker/)