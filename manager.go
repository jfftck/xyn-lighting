package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"github.com/grandcat/zeroconf"
)

type KeylightManager struct {
	keylights       map[string]*Keylight
	mu              sync.RWMutex
	callbacks       []func()
	configCallbacks []func()
	removeCallbacks []func(serialNumber string) // Callbacks for when a light is removed
	app             fyne.App
	lastScanTime    time.Time
	lastScanMutex   sync.Mutex
	saveChan        chan struct{}
	scanning        bool
	scanningMutex   sync.Mutex
}

func NewKeylightManager(app fyne.App) *KeylightManager {
	m := &KeylightManager{
		keylights:       make(map[string]*Keylight),
		callbacks:       []func(){},
		removeCallbacks: []func(string){},
		app:             app,
		saveChan:        make(chan struct{}, 100), // Buffered to prevent blocking
	}
	m.loadCachedKeylights()
	m.startSaveWorker()
	return m
}

type CachedKeylight struct {
	Hostname string         `json:"hostname"`
	Port     int            `json:"port"`
	State    KeylightState  `json:"state"`
	Config   KeylightConfig `json:"config"`
}

type CachedKeylightsMap map[string]CachedKeylight

func (m *KeylightManager) loadCachedKeylights() {
	debugLog("[INIT] KeylightManager initialized with %d cached lights\n", len(m.keylights))

	data := m.app.Preferences().String("keylights")
	if data == "" {
		debugLog("[LOAD] No cached keylights found - initializing empty map\n")
		debugLog("[LOAD] Keylight map initialized with %d lights\n", len(m.keylights))

		// Automatically scan for lights on first run
		go func() {
			debugLog("[FIRST RUN] Starting automatic mDNS scan for keylight discovery\n")
			if err := m.runMDNSScan(); err != nil {
				debugLog("[FIRST RUN] mDNS scan failed: %v\n", err)
			} else {
				debugLog("[FIRST RUN] Initial scan completed\n")
			}
		}()
		return
	}

	debugLog("[LOAD] Raw data: %s\n", data)

	var cachedMap CachedKeylightsMap
	if err := json.Unmarshal([]byte(data), &cachedMap); err != nil {
		// Try old array format
		var cached []CachedKeylight
		if err := json.Unmarshal([]byte(data), &cached); err != nil {
			// Try even older format (just hostnames)
			var hostnames []string
			if err := json.Unmarshal([]byte(data), &hostnames); err != nil {
				debugLog("[LOAD] Failed to unmarshal: %v\n", err)
				return
			}
			cachedMap = make(CachedKeylightsMap)
			for _, hostname := range hostnames {
				cachedMap[hostname] = CachedKeylight{Hostname: hostname}
			}
			debugLog("[LOAD] Converted old hostname array, %d lights\n", len(cachedMap))
		} else {
			// Convert array to map
			cachedMap = make(CachedKeylightsMap)
			for _, c := range cached {
				cachedMap[c.Hostname] = c
			}
			debugLog("[LOAD] Converted old array format, %d lights\n", len(cachedMap))
		}
	} else {
		debugLog("[LOAD] Loaded map format, %d lights\n", len(cachedMap))
	}

	// Load ALL cached lights - migrate from hostname keys to serialNumber keys
	for key, c := range cachedMap {
		m.mu.Lock()

		// Determine the proper key (serialNumber if available, otherwise hostname for migration)
		lightKey := c.Config.SerialNumber
		if lightKey == "" {
			lightKey = key // Use old hostname key temporarily
		}

		if _, exists := m.keylights[lightKey]; !exists {
			port := c.Port
			if port == 0 {
				port = 9123 // Default port
			}
			keylight := NewKeylightWithPort(c.Hostname, port)
			// Restore cached state and config (including the name!)
			keylight.State = c.State
			keylight.Config = c.Config
			m.keylights[lightKey] = keylight
			debugLog("[LOAD] Restored light: %s (serial: %s, name: %s)\n", c.Hostname, lightKey, c.Config.DisplayName)

			// Fetch fresh config and state in background
			go func(k *Keylight) {
				k.FetchConfig()
				k.FetchState()
			}(keylight)
		}
		m.mu.Unlock()
	}

	// Trigger initial UI update after loading cached lights
	if len(cachedMap) > 0 {
		m.notifyChange()
	}
}

// startSaveWorker runs a goroutine that handles all save operations
// This prevents race conditions and debounces saves to 1 minute after last change
func (m *KeylightManager) startSaveWorker() {
	go func() {
		var saveTimer *time.Timer

		for range m.saveChan {
			// Reset timer on each save request
			if saveTimer != nil {
				saveTimer.Stop()
			}

			// Save 1 minute after last change
			saveTimer = time.AfterFunc(1*time.Minute, func() {
				m.DoSave()
			})
		}
	}()
}

// requestSave queues a save operation (non-blocking)
func (m *KeylightManager) requestSave() {
	select {
	case m.saveChan <- struct{}{}:
	default:
		// Channel full, save already queued
	}
}

// DoSave performs the actual save (public for app shutdown)
func (m *KeylightManager) DoSave() {
	m.mu.RLock()
	lightCount := len(m.keylights)
	if lightCount == 0 {
		m.mu.RUnlock()
		debugLog("[SAVE] No lights to save\n")
		return
	}

	debugLog("[SAVE] Saving %d lights from memory:\n", lightCount)

	// Debug: List all lights in memory first
	for serialNumber, light := range m.keylights {
		debugLog("[SAVE] Memory contains: %s (serial: %s, name: %s)\n", light.Hostname, serialNumber, light.Config.DisplayName)
	}

	// Build map with serialNumber as key
	cachedMap := make(CachedKeylightsMap)
	for serialNumber, light := range m.keylights {
		cachedMap[serialNumber] = CachedKeylight{
			Hostname: light.Hostname,
			Port:     light.Port,
			State:    light.GetState(),
			Config:   light.Config,
		}
		debugLog("[SAVE] Adding to save map: %s (serial: %s, name: %s)\n", light.Hostname, serialNumber, light.Config.DisplayName)
	}
	m.mu.RUnlock()

	data, err := json.Marshal(cachedMap)
	if err != nil {
		debugLog("[SAVE] Marshal error: %v\n", err)
		return
	}

	debugLog("[SAVE] Final JSON (%d lights): %s\n", len(cachedMap), string(data))

	// Save the map structure
	m.app.Preferences().SetString("keylights", string(data))
	debugLog("[SAVE] Save complete\n")
}

// saveCachedKeylights is now just a wrapper that requests a save
func (m *KeylightManager) saveCachedKeylights() {
	debugLog("[SAVE REQUEST] Save requested, will execute in 1 minute\n")
	m.requestSave()
}

func (m *KeylightManager) AddChangeCallback(cb func()) {
	m.callbacks = append(m.callbacks, cb)
}

func (m *KeylightManager) AddConfigChangeCallback(cb func()) {
	m.configCallbacks = append(m.configCallbacks, cb)
}

func (m *KeylightManager) AddRemoveCallback(cb func(serialNumber string)) {
	m.removeCallbacks = append(m.removeCallbacks, cb)
}

func (m *KeylightManager) notifyChange() {
	for _, cb := range m.callbacks {
		go cb()
	}
}

func (m *KeylightManager) notifyConfigChange() {
	for _, cb := range m.configCallbacks {
		go cb()
	}
}

func (m *KeylightManager) Scan() error {
	return m.ScanWithForce(false)
}

func (m *KeylightManager) ScanWithForce(forceMDNS bool) error {
	// Check if this is a double-click (within 1 minute)
	m.lastScanMutex.Lock()
	now := time.Now()
	timeSinceLastScan := now.Sub(m.lastScanTime)
	isDoubleClick := timeSinceLastScan < time.Minute
	m.lastScanTime = now
	m.lastScanMutex.Unlock()

	// Force mDNS if double-clicked or explicitly requested
	if isDoubleClick || forceMDNS {
		return m.runMDNSScan()
	}

	// First, try to verify existing lights are still alive
	m.mu.RLock()
	existingLights := make([]*Keylight, 0, len(m.keylights))
	for _, light := range m.keylights {
		existingLights = append(existingLights, light)
	}
	m.mu.RUnlock()

	// Check if existing lights respond (parallel)
	for _, light := range existingLights {
		go func(l *Keylight) {
			l.FetchState()
		}(light)
	}

	// Only run mDNS scan if we have no lights or if any are not responding
	needsMDNS := len(existingLights) == 0
	if !needsMDNS {
		// Wait a moment for state checks to complete
		time.Sleep(500 * time.Millisecond)

		// Check if any lights are not responding
		for _, light := range existingLights {
			if light.GetError() != nil {
				needsMDNS = true
				break
			}
		}
	}

	// If all existing lights are responding, skip mDNS scan
	if !needsMDNS {
		return nil
	}

	return m.runMDNSScan()
}

func (m *KeylightManager) runMDNSScan() error {
	m.scanningMutex.Lock()
	m.scanning = true
	m.scanningMutex.Unlock()

	defer func() {
		m.scanningMutex.Lock()
		m.scanning = false
		m.scanningMutex.Unlock()
		// Notify config change once after scan completes
		// This updates settings UI with all newly discovered lights
		m.notifyConfigChange()
	}()

	// Run mDNS scan to discover new lights or find moved lights
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return err
	}

	entries := make(chan *zeroconf.ServiceEntry)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		err := resolver.Browse(ctx, "_elg._tcp", "local.", entries)
		if err != nil {
			return
		}
	}()

	discovered := make(map[string]bool)
	addressMap := make(map[string]string) // maps old hostname to new hostname

	for {
		select {
		case entry := <-entries:
			if entry == nil {
				continue
			}

			hostname := entry.HostName
			port := entry.Port
			if len(entry.AddrIPv4) > 0 {
				hostname = entry.AddrIPv4[0].String()
			}

			if _, exists := discovered[hostname]; !exists {
				discovered[hostname] = true

				// Check if this is an existing light with a different address
				m.mu.RLock()
				for _, light := range m.keylights {
					if light.Config.SerialNumber != "" &&
						entry.Instance != "" &&
						light.Hostname != hostname {
						// If we can match by serial number or instance name, update the address
						addressMap[light.Hostname] = hostname
					}
				}
				m.mu.RUnlock()

				// Check if this is truly a new discovery
				m.mu.RLock()
				isNewDiscovery := true
				for _, light := range m.keylights {
					if light.Hostname == hostname {
						isNewDiscovery = false
						break
					}
				}
				m.mu.RUnlock()

				if isNewDiscovery {
					debugLog("[SCAN DISCOVERY] New keylight found during scan: %s:%d\n", hostname, port)
				}

				// Only add if it doesn't already exist (never remove cached lights)
				m.AddKeylightIfNewWithPort(hostname, port)
			}

		case <-ctx.Done():
			// Update addresses for lights that moved
			for oldHostname, newHostname := range addressMap {
				m.UpdateKeylightAddress(oldHostname, newHostname)
			}

			// Request save - the save worker will handle it and debounce
			m.saveCachedKeylights()
			// Don't notify here - defer will handle it after scan completes
			return nil
		}
	}
}

func (m *KeylightManager) AddKeylightIfNewWithPort(hostname string, port int) {
	// Check if this hostname already exists in any light
	m.mu.RLock()
	exists := false
	for _, light := range m.keylights {
		if light.Hostname == hostname {
			exists = true
			break
		}
	}
	m.mu.RUnlock()

	if !exists {
		m.AddKeylightWithPort(hostname, port)
	}
}

func (m *KeylightManager) AddKeylightIfNew(hostname string) {
	// Check if this hostname already exists in any light
	m.mu.RLock()
	exists := false
	for _, light := range m.keylights {
		if light.Hostname == hostname {
			exists = true
			break
		}
	}
	m.mu.RUnlock()

	if !exists {
		m.AddKeylight(hostname)
	}
}

func (m *KeylightManager) AddKeylight(hostname string) {
	m.AddKeylightWithPort(hostname, 9123)
}

func (m *KeylightManager) AddKeylightWithPort(hostname string, port int) {
	// Log existing keys before adding
	m.mu.RLock()
	logKeylightMap("BEFORE AddKeylightWithPort", m.keylights)

	// First check if this hostname already exists (to avoid duplicates during migration)
	for _, light := range m.keylights {
		if light.Hostname == hostname {
			m.mu.RUnlock()
			debugLog("[ADD] Light with hostname %s already exists, skipping\n", hostname)
			return
		}
	}
	m.mu.RUnlock()

	keylight := NewKeylightWithPort(hostname, port)

	// Temporarily add with hostname as key until we get the serial number
	tempKey := "temp_" + hostname
	m.mu.Lock()
	m.keylights[tempKey] = keylight
	m.mu.Unlock()

	debugLog("[ADD] Temporarily added light %s to memory\n", hostname)

	go func() {
		// Try to fetch config with retries to get serial number
		debugLog("[CONFIG] Fetching config for %s\n", hostname)
		keylight.FetchConfigWithRetry(10)
		keylight.FetchState()

		serialNumber := keylight.Config.SerialNumber
		if serialNumber == "" {
			// Fallback to hostname if no serial number available
			serialNumber = hostname
			debugLog("[CONFIG] No serial number found for %s, using hostname as key\n", hostname)
		}

		debugLog("[CONFIG] Config fetched for %s (serial: %s, name: %s)\n", hostname, serialNumber, keylight.Config.DisplayName)

		// Move from temporary key to proper serial number key
		m.mu.Lock()
		delete(m.keylights, tempKey)

		// Check if this serial number already exists
		if _, exists := m.keylights[serialNumber]; !exists {
			m.keylights[serialNumber] = keylight
			debugLog("[ADD] Moved light to final key: %s\n", serialNumber)
		} else {
			debugLog("[ADD] Light with serial %s already exists, discarding duplicate\n", serialNumber)
		}
		m.mu.Unlock()

		// Request save after config is fetched (includes display name)
		m.saveCachedKeylights()
		// Only notify home UI, not settings UI
		// Settings UI should only update on user actions (name edit, remove)
		m.notifyChange()

		// Log final state after adding
		m.mu.RLock()
		logKeylightMap("AFTER AddKeylightWithPort", m.keylights)
		m.mu.RUnlock()
	}()
}

// AddLightByIP adds a light by IP address with optional custom name
func (m *KeylightManager) AddLightByIP(ip, customName string) error {
	// Log existing keys before adding
	m.mu.RLock()
	logKeylightMap("BEFORE AddLightByIP", m.keylights)

	// Check if light already exists by hostname
	for _, light := range m.keylights {
		if light.Hostname == ip {
			m.mu.RUnlock()
			return fmt.Errorf("light with IP %s already exists", ip)
		}
	}
	m.mu.RUnlock()

	// Create new keylight
	keylight := NewKeylightWithPort(ip, 9123)

	// Try to connect and verify it's a valid keylight
	err := keylight.FetchState()
	if err != nil {
		return fmt.Errorf("failed to connect to light at %s: %v", ip, err)
	}

	// Set custom name if provided
	if customName != "" {
		keylight.Config.DisplayName = customName
	}

	// Fetch config to get serial number
	keylight.FetchConfigWithRetry(3)

	serialNumber := keylight.Config.SerialNumber
	if serialNumber == "" {
		serialNumber = ip // Fallback to IP if no serial number
	}

	// Add to manager with serial number as key
	m.mu.Lock()
	if _, exists := m.keylights[serialNumber]; exists {
		m.mu.Unlock()
		return fmt.Errorf("light with serial number %s already exists", serialNumber)
	}
	m.keylights[serialNumber] = keylight
	m.mu.Unlock()

	debugLog("[ADD MANUAL] Added light %s (serial: %s) to memory with name '%s'\n", ip, serialNumber, customName)

	// Continue config fetching in background
	go func() {
		// If no custom name was provided, use the device name from config
		if customName == "" && keylight.Config.DisplayName != "" {
			debugLog("[CONFIG] Using device name '%s' for %s\n", keylight.Config.DisplayName, ip)
		}

		m.saveCachedKeylights()
		m.notifyChange()
		m.notifyConfigChange()

		// Log final state after adding
		m.mu.RLock()
		logKeylightMap("AFTER AddLightByIP", m.keylights)
		m.mu.RUnlock()
	}()

	return nil
}

func (m *KeylightManager) RemoveKeylight(serialNumber string) {
	m.mu.Lock()
	light := m.keylights[serialNumber]
	delete(m.keylights, serialNumber)
	m.mu.Unlock()

	if light != nil {
		debugLog("[REMOVE] Removed light %s (serial: %s) from memory\n", light.Hostname, serialNumber)
	} else {
		debugLog("[REMOVE] Removed light with serial: %s from memory\n", serialNumber)
	}

	// Notify remove callbacks (for group cleanup) - pass serial number
	for _, cb := range m.removeCallbacks {
		cb(serialNumber)
	}

	// Save and notify outside the lock to prevent deadlock
	m.saveCachedKeylights()
	// Notify config change for settings UI
	m.notifyConfigChange()
	m.notifyChange()
}

func (m *KeylightManager) UpdateKeylightAddress(oldHostname, newHostname string) {
	m.mu.Lock()
	// Find light by old hostname and update its hostname
	for _, light := range m.keylights {
		if light.Hostname == oldHostname {
			light.Hostname = newHostname
			m.mu.Unlock()

			go func() {
				light.FetchConfig()
				light.FetchState()
				// Don't save here - let the caller save once after all updates
				m.notifyChange()
			}()
			return
		}
	}
	m.mu.Unlock()
}

func (m *KeylightManager) GetKeylights() []*Keylight {
	m.mu.RLock()
	defer m.mu.RUnlock()

	lights := make([]*Keylight, 0, len(m.keylights))

	// Include ALL lights - never auto-remove
	for _, light := range m.keylights {
		lights = append(lights, light)
	}

	// Sort alphabetically by display name
	sortKeylights(lights)

	return lights
}

// GetKeylightsByIDs returns lights for the given hostnames/IDs, maintaining order and skipping missing ones
func (m *KeylightManager) GetKeylightsByIDs(lightIDs []string) []*Keylight {
	m.mu.RLock()
	defer m.mu.RUnlock()

	lights := make([]*Keylight, 0, len(lightIDs))
	for _, lightID := range lightIDs {
		if light, exists := m.keylights[lightID]; exists {
			lights = append(lights, light)
		}
	}

	return lights
}

// GetKeylight returns a single light by hostname/ID
func (m *KeylightManager) GetKeylight(lightID string) *Keylight {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.keylights[lightID]
}

func sortKeylights(lights []*Keylight) {
	// Simple bubble sort for small lists
	n := len(lights)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			name1 := lights[j].Config.DisplayName
			if name1 == "" {
				name1 = lights[j].Hostname
			}
			name2 := lights[j+1].Config.DisplayName
			if name2 == "" {
				name2 = lights[j+1].Hostname
			}

			if name1 > name2 {
				lights[j], lights[j+1] = lights[j+1], lights[j]
			}
		}
	}
}

func (m *KeylightManager) StartPolling() {
	ticker := time.NewTicker(2 * time.Second)
	pollCount := 0
	go func() {
		for range ticker.C {
			pollCount++
			m.mu.RLock()
			lights := make([]*Keylight, 0, len(m.keylights))
			for _, light := range m.keylights {
				lights = append(lights, light)
			}
			m.mu.RUnlock()

			for _, light := range lights {
				go func(l *Keylight) {
					l.FetchState()

					// Retry config fetch if light doesn't have a name yet
					if l.Config.DisplayName == "" && l.Config.SerialNumber == "" {
						if l.GetConfigFetchAttempts() < 10 {
							l.FetchConfig()
						}
					}

					// Retry pending state if needed
					if l.HasPendingState() {
						l.mu.RLock()
						pending := l.pendingState
						l.mu.RUnlock()

						if pending != nil {
							// Check if actual state matches pending
							actual := l.GetState()
							if actual.On != pending.On ||
								actual.Brightness != pending.Brightness ||
								actual.Temperature != pending.Temperature {
								// Retry the update
								l.UpdateState(*pending)
								// Notify UI to update button state
								m.notifyChange()
							} else {
								// State matches, clear pending
								l.mu.Lock()
								l.pendingState = nil
								l.mu.Unlock()
							}
						}
					}
				}(light)
			}

			// Only notify UI every 5 polls (10 seconds) to reduce flicker
			// unless there are pending states that need immediate feedback
			if pollCount%5 == 0 {
				m.notifyChange()
			}
		}
	}()
}
