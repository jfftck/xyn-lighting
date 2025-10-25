//go:build !debug && !race

package main

func debugLog(format string, args ...interface{}) {
	// No-op in release builds
}

func logKeylightMap(prefix string, keylights map[string]*Keylight) {
	// No-op in release builds
}

func logSettings(settings *Settings) {
	// No-op in release builds
}

func closeLogging() {
	// No-op in release builds
}
