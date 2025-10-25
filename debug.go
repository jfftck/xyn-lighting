//go:build debug || race

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	logFile   *os.File
	logger    *log.Logger
	logMutex  sync.Mutex
	logInited bool
)

func initLogging() {
	if logInited {
		return
	}

	// Create logs directory
	logDir := "logs"
	os.MkdirAll(logDir, 0755)

	// Create log file with timestamp
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(logDir, fmt.Sprintf("xynlighting_%s.log", timestamp))

	var err error
	logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("Failed to create log file: %v\n", err)
		return
	}

	logger = log.New(logFile, "", log.LstdFlags|log.Lmicroseconds)
	logInited = true

	fmt.Printf("Logging to: %s\n", logPath)
	logger.Printf("=== XynLighting Debug Session Started ===")
}

func debugLog(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)

	// Always print to console
	fmt.Print(message)

	// Also write to file if logging is initialized
	logMutex.Lock()
	defer logMutex.Unlock()

	if !logInited {
		initLogging()
	}

	if logger != nil {
		logger.Print(message)
	}
}

func logKeylightMap(prefix string, keylights map[string]*Keylight) {
	debugLog("[MAP LOG] %s - Current keylight map (%d lights):\n", prefix, len(keylights))
	for key, light := range keylights {
		serialNum := light.Config.SerialNumber
		if serialNum == "" {
			serialNum = "NO_SERIAL"
		}
		debugLog("[MAP LOG]   Key: %s -> Hostname: %s, Serial: %s, Name: %s\n",
			key, light.Hostname, serialNum, light.Config.DisplayName)
	}
	if len(keylights) == 0 {
		debugLog("[MAP LOG]   (empty map)\n")
	}
}

func logSettings(settings *Settings) {
	debugLog("[SETTINGS LOG] Current settings:\n")
	debugLog("[SETTINGS LOG]   GlobalSync: %t\n", settings.GlobalSync)
	debugLog("[SETTINGS LOG]   ActiveGroup: %s\n", settings.ActiveGroup)
	debugLog("[SETTINGS LOG]   Groups (%d):\n", len(settings.Groups))
	for i, group := range settings.Groups {
		debugLog("[SETTINGS LOG]     Group %d: %s (%d lights)\n", i, group.Name, len(group.LightIDs))
		for j, lightID := range group.LightIDs {
			debugLog("[SETTINGS LOG]       Light %d: %s\n", j, lightID)
		}
	}
}

func closeLogging() {
	logMutex.Lock()
	defer logMutex.Unlock()

	if logger != nil {
		logger.Printf("=== XynLighting Debug Session Ended ===")
	}

	if logFile != nil {
		logFile.Close()
		logFile = nil
	}

	logInited = false
}
