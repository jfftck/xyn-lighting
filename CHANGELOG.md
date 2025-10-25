# Keylight Commander - Complete Changelog

## Version 1.0.0

### Overview
Keylight Commander is a cross-platform application for controlling Elgato Key Lights, built with Go and Fyne. This changelog documents all features, fixes, and technical implementations.

---

## Features

### Core Functionality
- **Light Discovery**: Automatic discovery via mDNS with intelligent caching
- **Light Control**: Adjust brightness (3-100%), color temperature (143-344), and power state
- **Sync Mode**: Unified controls for all lights with single interface
- **Individual Mode**: Separate controls for each light
- **Persistent Storage**: All settings and light configurations cached locally
- **System Tray**: Minimize to system tray with show/hide menu
- **Cross-Platform**: Supports macOS, Windows, and Linux

### UI Features
- **Alphabetical Sorting**: Lights sorted by display name
- **Settings Management**: View and remove lights from settings panel
- **Visual Feedback**: Red indicators for non-responsive lights
- **Icon-Based Controls**: Power button uses intuitive filled/empty circle icons
- **Responsive UI**: Immediate feedback on all interactions
- **Error Display**: Clear error messages with retry status

---

## Technical Implementation

### State Persistence and UI Stability

#### Persistent Cache
The application stores complete light information:
- Hostname/IP address and port number
- Last known state (power, brightness, temperature)
- Configuration (display name, serial number, firmware version, etc.)

**Benefits:**
- Lights appear immediately on app startup
- Offline lights remain visible with cached information
- Automatic reconnection when lights come back online

#### Stable UI
UI only rebuilds when necessary:
- When number of lights changes (add/remove)
- When sync mode is toggled
- NOT during scans or polling

**Prevents:**
- Flickering during scans
- Lights temporarily disappearing
- UI jumping around

#### Cache Format
```json
[
  {
    "hostname": "192.168.1.100",
    "port": 9123,
    "state": {
      "on": 1,
      "brightness": 50,
      "temperature": 200
    },
    "config": {
      "displayName": "Key Light",
      "serialNumber": "ABC123",
      "firmwareVersion": "1.0.3",
      "macAddress": "AA:BB:CC:DD:EE:FF"
    }
  }
]
```

### mDNS Caching Implementation

#### Strategy
1. **Cache IP Address and Port**: Store hostname (IP) and port in preferences
2. **Check Liveness via HTTP**: Direct HTTP request to cached IP:port
3. **mDNS Only When Needed**: Scan only if lights don't respond or on double-click

#### Scan Logic
```
User clicks Refresh
    ↓
Check all cached lights (parallel HTTP requests)
    ↓
Wait 500ms for responses
    ↓
All lights responding? → Skip mDNS, done!
    ↓
Any light not responding? → Run mDNS scan
    ↓
Discover new/moved lights
    ↓
Update cache with new IP:port
```

#### Performance Comparison
**Before (Always mDNS):**
- Refresh time: ~5 seconds
- Network traffic: High
- Resource usage: Intensive

**After (Smart Caching):**
- Refresh time: ~500ms (10x faster when lights online)
- Network traffic: Minimal
- Resource usage: Efficient

#### Double-Click Force Scan
- Clicking refresh twice within 1 minute forces full mDNS scan
- Useful for discovering new lights when all existing lights are online
- Bypasses HTTP check optimization

### Retry Logic for Light Configuration

#### When Retries Occur
**Initial Discovery:**
1. App attempts to fetch config immediately
2. If fails, retries up to 10 times
3. Uses exponential backoff (1s, 2s, 3s, etc.)
4. Light shown in UI even without config

**During Polling:**
- Every 2 seconds, checks if light has name
- If not, and attempts < 10, retries config fetch
- Stops after 10 attempts

#### Exponential Backoff
```
Attempt 1: Immediate
Attempt 2: Wait 1 second
Attempt 3: Wait 2 seconds
...
Attempt 10: Wait 9 seconds
Total: ~45 seconds maximum
```

#### Removal Criteria
**Automatic Removal:**
- No display name AND no serial number
- 10+ config fetch attempts failed
- Never had a cached name

**Manual Removal:**
- "Remove" button in home view (when errors shown)
- "Remove" button in settings view (any time)

### Light Validation and Error Display

#### Valid Lights
A light is valid if it has:
- Display name (preferred), OR
- Serial number

#### Visual Error Feedback
**Individual Mode:**
- Non-responsive light name: RED text
- Power button: Red background (DangerImportance)
- Error message displayed below controls
- Remove button available

**Sync Mode:**
- Subheading text: RED when any light non-responsive
- Format: "Controlling: Light 1, Light 2, Light 3" (in red)
- Unified controls still functional
- Clear at-a-glance status

#### Error Detection
Non-responsive criteria:
1. Network error (cannot connect)
2. Stale state (no successful fetch in 10+ seconds)
3. HTTP error (device returns error status)

### Power Button Improvements

#### Icon-Based Design
**Before:** Text button "Power"
**After:** Icon button showing current state
- **On**: RadioButtonCheckedIcon (filled circle)
- **Off**: RadioButtonIcon (empty circle)

#### Immediate UI Response
**Before:** No feedback until next polling cycle (up to 10 seconds)
**After:** UI updates immediately (100ms after click)

**Implementation:**
```go
powerBtn := widget.NewButtonWithIcon("", powerIcon, func() {
    light.UpdateState(state)
    
    // Force UI refresh after 100ms
    go func() {
        time.Sleep(100 * time.Millisecond)
        a.keylights.notifyChange()
    }()
})
```

#### State Verification Loop
Polling checks if pending state matches actual state:
- If mismatch: Retry command and update UI
- If match: Clear pending state
- Continuous verification until state syncs

#### Button Importance Colors
- **On**: HighImportance (blue/accent color)
- **Off**: MediumImportance (normal color)
- **Error**: DangerImportance (red color)

### Settings Storage

#### OS-Specific Locations
**Linux:** `~/.config/fyne/com.keylightcommander.app/preferences.json`
- Follows XDG Base Directory Specification

**macOS:** `~/Library/Preferences/com.keylightcommander.app/preferences.json`
- Follows Apple's File System Programming Guide

**Windows:** `%APPDATA%\fyne\com.keylightcommander.app\preferences.json`
- Follows Windows Application Data guidelines
- Supports roaming profiles in domain environments

#### What's Stored
```json
{
  "settings": "{\"globalSync\":true}",
  "keylights": "[{\"hostname\":\"192.168.1.100\",\"port\":9123,\"state\":{...},\"config\":{...}}]"
}
```

#### Benefits
- Cross-platform consistency
- Standards compliance
- Automatic directory management
- Atomic writes prevent corruption
- Roaming support on Windows

---

## Bug Fixes

### 1. Cache Loading Fix
**Problem:** Lights with cached names not appearing on startup

**Root Cause:** Logic error skipping all cached lights during load

**Fix:** Removed redundant validation check - trust cached data

**Result:** Lights appear immediately on startup with cached names

### 2. Refresh Button Removing Lights
**Problem:** Lights with cached names removed during refresh

**Root Cause:** `ShouldRemove()` not considering cached names

**Fix:** 
- Modified `ShouldRemove()` to never remove lights with cached names
- Added `HasCachedName()` method
- Lights with cached names persist even when offline

### 3. Settings Remove Button Freeze
**Problem:** App froze when clicking remove in settings

**Root Cause:** Deadlock from nested lock acquisition (RLock → callback → WLock)

**Fix:**
- Release locks before calling `saveCachedKeylights()` and `notifyChange()`
- Prevents nested lock acquisition

### 4. System Tray Icon Missing
**Problem:** No system tray icon

**Fix:**
- Added system tray menu using Fyne's `desktop.App` interface
- Implemented Show/Hide menu items
- Window close intercept to hide instead of quit

### 5. Sync Controls Not Working
**Problem:** Individual controls shown even when sync enabled

**Fix:**
- Added `createSyncedControlsWidget()` for unified controls
- Shows "Key Lights" header with list of all controlled lights
- All changes apply to all lights simultaneously

### 6. UI Flickering During Scans
**Problem:** Lights disappeared temporarily during refresh

**Fix:**
- UI only rebuilds when light count or sync mode changes
- Preserves lights in manager during refresh
- Always refreshes to update state values

### 7. No Timeout/Retry Logic
**Problem:** No error handling for network timeouts

**Fix:**
- Added `lastSuccessfulFetch` timestamp
- Added `pendingState` for command verification
- Implemented `IsStale()` method (>10 seconds)
- Automatic retry in polling loop
- Increased HTTP timeouts to 3 seconds

---

## UI Changes

### Home View
- Refresh button (icon) on right side of toolbar
- Removed "Power All On" button for cleaner interface
- Power buttons use icons (filled/empty circles)
- Sync mode shows unified controls with light list
- Individual mode shows separate controls per light
- Error states show red indicators with messages

### Settings View
- Removed redundant "Settings" label at top
- "Key Lights" section with scrollable list
- Each light has "Remove" button
- List stretches to fill available space
- Alphabetically sorted by display name
- Empty state message when no lights configured

### Visual Feedback
- Red name labels for non-responsive lights (individual mode)
- Red subheading text when any light non-responsive (sync mode)
- Power button icons reflect current state
- Immediate UI updates on all interactions
- Clear error messages with retry status

---

## Behavior Changes

### Scan/Refresh
- Only discovers and adds new lights
- Never removes existing cached lights
- Updates addresses if light moved to new IP
- Preserves all cached state
- Double-click within 1 minute forces full mDNS scan

### Manual Removal
- Only way to remove lights from system
- Available in home view (when errors shown)
- Available in settings view (any time)
- Permanent removal from cache

### State Persistence
- All light state and config cached
- Restored on app restart
- Background updates transparent to user
- Offline lights remain visible

### UI Updates
- Rebuilds only when light count or sync mode changes
- Always refreshes to show current state values
- No flickering during scans or polling
- Immediate feedback on all interactions

### Light Validation
- Retries up to 10 times before removal
- Exponential backoff between retries
- Automatic removal only after 10 failed attempts
- Lights with cached names never auto-removed

---

## Technical Details

### Polling Strategy
- Interval: Every 2 seconds
- Method: Direct HTTP to cached IP:port
- UI refresh: Every 10 seconds (or when light count changes)
- Immediate retry for pending state mismatches
- Timeout detection after 10 seconds

### HTTP Configuration
- Timeout: 3 seconds per request
- Endpoints:
  - State: `http://{hostname}:{port}/elgato/lights`
  - Config: `http://{hostname}:{port}/elgato/accessory-info`
- Method: GET for fetch, PUT for update
- Headers: `Content-Type: application/json`

### State Management
- Optimistic UI updates (immediate)
- Background verification (polling)
- Automatic retry (if mismatch)
- Pending state tracking
- Error state handling

### Deadlock Prevention
1. Never hold lock while calling methods that might acquire locks
2. Release locks before calling callbacks
3. Use separate lock acquisitions for independent operations
4. Async callbacks (non-blocking)

### Lock Hierarchy
```
Read Lock (RLock)
  ↓
Release
  ↓
Write Lock (Lock) - in separate method call
```

---

## Performance

### Startup
- Instant light display from cache
- Background fetch for fresh data
- No waiting for network scan

### Refresh
- 500ms when all lights online (HTTP check)
- 5.5 seconds when lights offline (mDNS scan)
- 10x faster in normal operation

### UI Responsiveness
- 100ms power button feedback
- Real-time slider updates
- No blocking operations
- Async callbacks

### Resource Usage
- Minimal network traffic (cached IP:port)
- mDNS only when necessary
- Efficient polling (2 second interval)
- Low CPU and memory footprint

---

## Testing Scenarios

### Normal Operation
1. App starts → Lights appear immediately
2. Click power → Icon changes instantly
3. Adjust sliders → Smooth updates
4. Click refresh → Quick HTTP check
5. All lights respond → No mDNS scan

### Light Offline
1. Light goes offline → Red indicators appear
2. Error message displayed
3. Other lights continue working
4. Automatic retry in background
5. Light reconnects → Indicators clear

### Network Issues
1. Temporary network down → Lights show cached state
2. Network returns → Automatic reconnection
3. IP address changed → mDNS discovers new IP
4. Cache updated → Light reconnects

### First Run
1. No cached lights → Empty state
2. Click refresh → mDNS scan
3. Lights discovered → Added to cache
4. Future runs → Instant display

---

## Future Enhancements

### Possible Improvements
1. Animation during state changes
2. Custom power icon design
3. Haptic feedback (supported platforms)
4. Optional click sounds
5. Progress indicators for pending commands
6. TTL for cache entries
7. Background periodic mDNS refresh
8. Network change detection
9. Manual IP entry option

### Not Recommended
1. Aggressive caching (could miss changes)
2. No mDNS (some lights only discoverable via mDNS)
3. Long timeouts (would delay error detection)
4. Blocking UI (would feel slow)
5. No optimistic updates (would feel unresponsive)

---

## Development Notes

### Building
```bash
cd go
go mod download
go build -o keylight-commander
```

### Distribution
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
fyne package -os darwin -icon ../app-icon.png
```

### Testing
```bash
# Run with custom preferences directory
export FYNE_PREFERENCES_DIR=/tmp/test-prefs
./keylight-commander
```

### Debugging
```bash
# Enable Fyne logging
export FYNE_THEME=light
export FYNE_SCALE=1.0
./keylight-commander
```

---

## Credits

Built with:
- **Go**: Programming language
- **Fyne**: Cross-platform UI framework
- **zeroconf**: mDNS/DNS-SD library

Platform standards followed:
- XDG Base Directory Specification (Linux)
- Apple File System Programming Guide (macOS)
- Windows Application Data guidelines (Windows)

---

## License

See LICENSE file for details.
