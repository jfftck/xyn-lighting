# Keylight Commander - Go + Fyne

A Go port of Keylight Commander using Fyne for the UI.

## Features

- Scan for Elgato Key Lights via mDNS
- Control brightness, temperature, and power
- Sync controls across all lights (unified control mode)
- Alphabetically sorted light list
- Manage lights from settings (view and remove)
- System tray icon with show/hide menu
- Persistent light caching across restarts
- Automatic retry on connection failures
- Visual feedback for connection issues
- Cross-platform (macOS, Windows, Linux)

## Prerequisites

- Go 1.21 or later
- Fyne dependencies for your platform

### Platform-specific dependencies

**Linux:**
```bash
sudo apt-get install gcc libgl1-mesa-dev xorg-dev
```

**macOS:**
```bash
xcode-select --install
```

**Windows:**
- Install MinGW-w64 or TDM-GCC

## Installation

### Local Development Build

```bash
cd go
go mod download
go build -o keylight-commander
```

### Cross-Platform Building

For building distributable binaries for multiple platforms, use the fyne-cross build system:

```bash
# Setup cross-platform build environment (one-time)
./setup-cross-build.sh

# Build for common platforms (Linux, Windows, macOS)
./build-cross-simple.sh

# Build for all platforms and architectures
./build-cross.sh

# Build and create distributable packages
./build-cross-package.sh
```

See [CROSS_PLATFORM_BUILD.md](CROSS_PLATFORM_BUILD.md) for detailed cross-platform building instructions.

## Settings Storage

Settings are automatically stored in OS-appropriate locations:
- **Linux**: `~/.config/fyne/com.keylightcommander.app/preferences.json`
- **macOS**: `~/Library/Preferences/com.keylightcommander.app/preferences.json`
- **Windows**: `%APPDATA%\fyne\com.keylightcommander.app\preferences.json`

See [SETTINGS_STORAGE.md](SETTINGS_STORAGE.md) for details.

## Running

```bash
./keylight-commander
```

## Building for distribution

```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
fyne package -os darwin -icon ../app-icon.png
```

## Project Structure

- `main.go` - Application entry point and main app structure
- `keylight.go` - Keylight device communication
- `manager.go` - Device discovery and management
- `settings.go` - Application settings persistence
- `ui_home.go` - Home view with light controls
- `ui_settings.go` - Settings view
