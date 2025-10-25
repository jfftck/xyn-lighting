package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type KeylightState struct {
	On          int `json:"on"`
	Brightness  int `json:"brightness"`
	Temperature int `json:"temperature"`
}

// Temperature conversion functions
// Elgato uses range 143-344 which maps to 2900K-7000K
const (
	MinElgatoTemp = 143
	MaxElgatoTemp = 344
	MinKelvin     = 2900
	MaxKelvin     = 7000
)

// ElgatoToKelvin converts Elgato temperature value to Kelvin
// Note: Elgato scale is inverted - lower values = warmer (higher K)
func ElgatoToKelvin(elgato int) int {
	// Inverted mapping: 143 → 7000K (warm), 344 → 2900K (cool)
	if elgato < MinElgatoTemp {
		elgato = MinElgatoTemp
	}
	if elgato > MaxElgatoTemp {
		elgato = MaxElgatoTemp
	}
	kelvin := MaxKelvin - (elgato-MinElgatoTemp)*(MaxKelvin-MinKelvin)/(MaxElgatoTemp-MinElgatoTemp)
	return kelvin
}

// KelvinToElgato converts Kelvin to Elgato temperature value
// Note: Elgato scale is inverted - higher K = lower Elgato value
func KelvinToElgato(kelvin int) int {
	// Inverted mapping: 7000K → 143 (warm), 2900K → 344 (cool)
	if kelvin < MinKelvin {
		kelvin = MinKelvin
	}
	if kelvin > MaxKelvin {
		kelvin = MaxKelvin
	}
	elgato := MaxElgatoTemp - (kelvin-MinKelvin)*(MaxElgatoTemp-MinElgatoTemp)/(MaxKelvin-MinKelvin)
	return elgato
}

type KeylightConfig struct {
	ProductName     string `json:"productName"`
	SerialNumber    string `json:"serialNumber"`
	FirmwareVersion string `json:"firmwareVersion"`
	DisplayName     string `json:"displayName"`
	MacAddress      string `json:"macAddress"`
}

type Keylight struct {
	Hostname            string
	Port                int
	State               KeylightState
	Config              KeylightConfig
	Error               error
	lastSuccessfulFetch time.Time
	pendingState        *KeylightState
	configFetchAttempts int
	mu                  sync.RWMutex
}

func NewKeylight(hostname string) *Keylight {
	return NewKeylightWithPort(hostname, 9123)
}

func NewKeylightWithPort(hostname string, port int) *Keylight {
	return &Keylight{
		Hostname: hostname,
		Port:     port,
		State: KeylightState{
			On:          0,
			Brightness:  3,
			Temperature: 143,
		},
		lastSuccessfulFetch: time.Now(),
	}
}

func (k *Keylight) FetchState() error {
	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("http://%s:%d/elgato/lights", k.Hostname, k.Port)
	resp, err := client.Get(url)
	if err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("status code: %d", resp.StatusCode)
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	var result struct {
		Lights []KeylightState `json:"lights"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	if len(result.Lights) > 0 {
		k.mu.Lock()
		k.State = result.Lights[0]
		k.Error = nil
		k.lastSuccessfulFetch = time.Now()
		k.mu.Unlock()
	}

	return nil
}

func (k *Keylight) FetchConfig() error {
	return k.FetchConfigWithRetry(1)
}

func (k *Keylight) FetchConfigWithRetry(maxRetries int) error {
	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("http://%s:%d/elgato/accessory-info", k.Hostname, k.Port)

	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := client.Get(url)
		if err != nil {
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			k.mu.Lock()
			k.configFetchAttempts++
			k.mu.Unlock()
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			k.mu.Lock()
			k.configFetchAttempts++
			k.mu.Unlock()
			return fmt.Errorf("status code: %d", resp.StatusCode)
		}

		if err := json.NewDecoder(resp.Body).Decode(&k.Config); err != nil {
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			k.mu.Lock()
			k.configFetchAttempts++
			k.mu.Unlock()
			return err
		}

		// Success - reset attempt counter
		k.mu.Lock()
		k.configFetchAttempts = 0
		k.mu.Unlock()
		return nil
	}

	return fmt.Errorf("max retries exceeded")
}

func (k *Keylight) GetConfigFetchAttempts() int {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.configFetchAttempts
}

func (k *Keylight) ShouldRemove() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	// Never remove if we have a cached name (even if current fetch fails)
	// Only remove if no display name/serial AND we've tried 10+ times AND never had a name
	hasName := k.Config.DisplayName != "" || k.Config.SerialNumber != ""
	return !hasName && k.configFetchAttempts >= 10
}

func (k *Keylight) HasCachedName() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.Config.DisplayName != "" || k.Config.SerialNumber != ""
}

func (k *Keylight) UpdateState(state KeylightState) error {
	// Store pending state for verification
	k.mu.Lock()
	k.pendingState = &state
	k.State = state // Optimistically update UI
	k.mu.Unlock()

	payload := map[string]any{
		"numberOfLights": 1,
		"lights":         []KeylightState{state},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("http://%s:%d/elgato/lights", k.Hostname, k.Port)
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(data))
	if err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		err := fmt.Errorf("status code: %d, body: %s", resp.StatusCode, string(body))
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	k.mu.Lock()
	k.Error = nil
	k.pendingState = nil
	k.mu.Unlock()

	return nil
}

func (k *Keylight) HasPendingState() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.pendingState != nil
}

func (k *Keylight) IsStale() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return time.Since(k.lastSuccessfulFetch) > 10*time.Second
}

func (k *Keylight) GetState() KeylightState {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.State
}

func (k *Keylight) GetError() error {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.Error
}

// Identify makes the keylight blink to help identify it physically
func (k *Keylight) Identify() error {
	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("http://%s:%d/elgato/identify", k.Hostname, k.Port)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("identify failed: status code %d", resp.StatusCode)
		k.mu.Lock()
		k.Error = err
		k.mu.Unlock()
		return err
	}

	k.mu.Lock()
	k.Error = nil
	k.mu.Unlock()

	return nil
}
