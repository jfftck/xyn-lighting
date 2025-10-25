package main

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// DebouncedUpdater handles debounced updates with smooth transitions
type DebouncedUpdater struct {
	timer           *time.Timer
	currentValue    float64
	targetValue     float64
	updateFunc      func(float64)
	isTransitioning bool
}

// NewDebouncedUpdater creates a new debounced updater
func NewDebouncedUpdater(updateFunc func(float64)) *DebouncedUpdater {
	return &DebouncedUpdater{
		updateFunc: updateFunc,
	}
}

// Update schedules an update with debouncing and smooth transitions
func (d *DebouncedUpdater) Update(newValue float64) {
	// If we have an active timer, stop it
	if d.timer != nil {
		d.timer.Stop()
	}

	// If we're not currently transitioning, set current value
	if !d.isTransitioning {
		d.currentValue = newValue
	}

	d.targetValue = newValue

	// Calculate the difference and determine if we need smooth transition
	diff := math.Abs(d.targetValue - d.currentValue)

	if diff <= 4 {
		// Small change - debounce for 150ms then update directly
		d.timer = time.AfterFunc(150*time.Millisecond, func() {
			d.currentValue = d.targetValue
			d.updateFunc(d.targetValue)
			d.isTransitioning = false
		})
	} else {
		// Large change - start smooth transition
		d.startSmoothTransition()
	}
}

// startSmoothTransition creates a smooth fade between values
func (d *DebouncedUpdater) startSmoothTransition() {
	d.isTransitioning = true

	startValue := d.currentValue
	endValue := d.targetValue
	totalDiff := math.Abs(endValue - startValue)

	// Calculate number of steps (max difference of 4 per step)
	steps := int(math.Ceil(totalDiff / 4))
	if steps < 1 {
		steps = 1
	}

	// Total transition time is 750ms
	stepDuration := 750 * time.Millisecond / time.Duration(steps)

	currentStep := 0

	var stepFunc func()
	stepFunc = func() {
		currentStep++

		// Calculate interpolated value
		progress := float64(currentStep) / float64(steps)
		if progress > 1 {
			progress = 1
		}

		// Smooth easing function (ease-out)
		easedProgress := 1 - math.Pow(1-progress, 3)

		interpolatedValue := startValue + (endValue-startValue)*easedProgress
		d.currentValue = interpolatedValue

		// Update the lights
		d.updateFunc(interpolatedValue)

		// Continue transition if not complete
		if currentStep < steps && d.targetValue == endValue {
			d.timer = time.AfterFunc(stepDuration, stepFunc)
		} else {
			// Transition complete
			d.currentValue = d.targetValue
			d.updateFunc(d.targetValue)
			d.isTransitioning = false
		}
	}

	// Start the transition
	d.timer = time.AfterFunc(stepDuration, stepFunc)
}

func (a *App) createHomeView() fyne.CanvasObject {
	lightsContainer := container.NewVBox()

	var lastLightCount int
	var lastSyncMode bool
	var lastActiveGroup string
	var lastLightNames string
	var lastGroupCount int

	updateUI := func() {
		lights := a.keylights.GetKeylights()
		currentSyncMode := a.settings.GlobalSync
		currentActiveGroup := a.settings.ActiveGroup
		currentGroupCount := len(a.settings.Groups)

		// Create current light names string for comparison
		var currentLightNames []string
		for _, light := range lights {
			displayName := light.Config.DisplayName
			if displayName == "" {
				displayName = light.Hostname
			}
			currentLightNames = append(currentLightNames, displayName)
		}
		currentNamesStr := joinStrings(currentLightNames, ", ")

		// Rebuild UI if light count, sync mode, active group, group count, or names changed
		needsRebuild := len(lights) != lastLightCount ||
			currentSyncMode != lastSyncMode ||
			currentActiveGroup != lastActiveGroup ||
			currentGroupCount != lastGroupCount ||
			currentNamesStr != lastLightNames

		if needsRebuild {
			// Clear existing content using RemoveAll instead of replacing Objects
			lightsContainer.RemoveAll()

			if len(lights) == 0 {
				emptyLabel := widget.NewLabel("No keylights found. Use Settings tab to scan for devices or add lights manually.")
				emptyLabel.Wrapping = fyne.TextWrapWord
				lightsContainer.Add(emptyLabel)
			} else if currentSyncMode {
				// Show group-based controls when sync is enabled
				a.addGroupBasedControls(lightsContainer, lights)
			} else {
				// Show individual controls for all lights (grouped and ungrouped)
				for _, light := range lights {
					lightsContainer.Add(a.createKeylightWidget(light))
				}
			}

			lastLightCount = len(lights)
			lastSyncMode = currentSyncMode
			lastActiveGroup = currentActiveGroup
			lastGroupCount = currentGroupCount
			lastLightNames = currentNamesStr
		}

		// Always refresh to update state values
		lightsContainer.Refresh()
	}

	a.keylights.AddChangeCallback(func() {
		fyne.Do(updateUI)
	})
	a.keylights.AddConfigChangeCallback(func() { // Listen for config changes (names)
		fyne.Do(updateUI)
	})
	a.settings.AddChangeCallback(func() {
		fyne.Do(updateUI)
	})

	// Initial UI update
	updateUI()

	a.keylights.StartPolling()

	return container.NewVScroll(lightsContainer)
}

// KeylightControlsConfig holds the configuration for creating keylight controls with data bindings
type KeylightControlsConfig struct {
	HeaderText         string
	SubheadingText     string
	PowerBinding       binding.Bool  // Two-way binding for power state
	BrightnessBinding  binding.Float // Two-way binding for brightness (3-100)
	TemperatureBinding binding.Float // Two-way binding for temperature (in Kelvin)
	ShowRemoveBtn      bool
	RemoveFunc         func() // Function to call when remove button is pressed

	// Debounced update functions for actual light updates
	PowerUpdateFunc       func(bool)    // Called with debouncing for power changes
	BrightnessUpdateFunc  func(float64) // Called with debouncing for brightness changes
	TemperatureUpdateFunc func(float64) // Called with debouncing for temperature changes
}

// createKeylightControls creates a reusable set of power, brightness, and temperature controls using data bindings
func (a *App) createKeylightControls(config KeylightControlsConfig) fyne.CanvasObject {
	// Create debounced updaters for light updates
	var powerUpdater *DebouncedUpdater
	var brightnessUpdater *DebouncedUpdater
	var temperatureUpdater *DebouncedUpdater

	if config.PowerUpdateFunc != nil {
		powerUpdater = NewDebouncedUpdater(func(value float64) {
			config.PowerUpdateFunc(value > 0.5) // Convert float to bool
		})
	}

	if config.BrightnessUpdateFunc != nil {
		brightnessUpdater = NewDebouncedUpdater(config.BrightnessUpdateFunc)
	}

	if config.TemperatureUpdateFunc != nil {
		temperatureUpdater = NewDebouncedUpdater(config.TemperatureUpdateFunc)
	}

	// Header
	headerLabel := widget.NewLabel(config.HeaderText)
	headerLabel.TextStyle = fyne.TextStyle{Bold: true}

	var subheadingLabel *widget.Label
	if config.SubheadingText != "" {
		subheadingLabel = widget.NewLabel(config.SubheadingText)
	}

	// Power button with data binding
	powerBtn := widget.NewButtonWithIcon("", loadPowerToggleIcon(), func() {
		// Toggle power state through binding (immediate UI update)
		currentPower, _ := config.PowerBinding.Get()
		config.PowerBinding.Set(!currentPower)
	})

	// Update button appearance based on binding (immediate UI update)
	config.PowerBinding.AddListener(binding.NewDataListener(func() {
		if power, err := config.PowerBinding.Get(); err == nil {
			if power {
				powerBtn.Importance = widget.HighImportance
			} else {
				powerBtn.Importance = widget.MediumImportance
			}
			powerBtn.Refresh()

			// Trigger debounced light update
			if powerUpdater != nil {
				if power {
					powerUpdater.Update(1.0)
				} else {
					powerUpdater.Update(0.0)
				}
			}
		}
	}))

	// Set initial button state
	if power, err := config.PowerBinding.Get(); err == nil {
		if power {
			powerBtn.Importance = widget.HighImportance
		} else {
			powerBtn.Importance = widget.MediumImportance
		}
	}

	// Brightness controls with data binding
	brightnessLabel := widget.NewLabel("")
	brightnessSlider := widget.NewSlider(3, 100)

	// Bind slider to brightness binding (immediate UI update)
	brightnessSlider.Bind(config.BrightnessBinding)

	// Update label and trigger debounced light update when brightness changes
	config.BrightnessBinding.AddListener(binding.NewDataListener(func() {
		if brightness, err := config.BrightnessBinding.Get(); err == nil {
			// Immediate UI update
			brightnessLabel.SetText(fmt.Sprintf("Brightness: %d%%", int(brightness)))

			// Trigger debounced light update
			if brightnessUpdater != nil {
				brightnessUpdater.Update(brightness)
			}
		}
	}))

	// Set initial brightness label
	if brightness, err := config.BrightnessBinding.Get(); err == nil {
		brightnessLabel.SetText(fmt.Sprintf("Brightness: %d%%", int(brightness)))
	}

	// Temperature controls with data binding
	tempLabel := widget.NewLabel("")
	tempSlider := widget.NewSlider(float64(MinKelvin), float64(MaxKelvin))
	tempSlider.Step = 50

	// Create inverted binding for temperature slider (7000K on left, 2900K on right)
	invertedTempBinding := binding.NewFloat()

	// Sync inverted binding with temperature binding
	config.TemperatureBinding.AddListener(binding.NewDataListener(func() {
		if kelvin, err := config.TemperatureBinding.Get(); err == nil {
			// Immediate UI updates
			invertedValue := float64(MaxKelvin+MinKelvin) - kelvin
			invertedTempBinding.Set(invertedValue)
			tempLabel.SetText(fmt.Sprintf("Temperature: %dK", int(kelvin)))

			// Trigger debounced light update
			if temperatureUpdater != nil {
				temperatureUpdater.Update(kelvin)
			}
		}
	}))

	// Update temperature binding when inverted slider changes
	invertedTempBinding.AddListener(binding.NewDataListener(func() {
		if invertedValue, err := invertedTempBinding.Get(); err == nil {
			actualKelvin := float64(MaxKelvin+MinKelvin) - invertedValue
			config.TemperatureBinding.Set(actualKelvin)
		}
	}))

	// Bind slider to inverted binding
	tempSlider.Bind(invertedTempBinding)

	// Set initial temperature values
	if kelvin, err := config.TemperatureBinding.Get(); err == nil {
		tempLabel.SetText(fmt.Sprintf("Temperature: %dK", int(kelvin)))
		invertedValue := float64(MaxKelvin+MinKelvin) - kelvin
		invertedTempBinding.Set(invertedValue)
	}

	// Create gradient backgrounds
	brightnessBackground := createBrightnessGradient()
	tempBackground := createTemperatureGradient()

	// Build the container
	content := container.NewVBox(
		headerLabel,
	)

	if subheadingLabel != nil {
		content.Add(subheadingLabel)
	}

	content.Add(widget.NewSeparator())

	// Power button container
	powerContainer := container.NewHBox(powerBtn)
	if config.ShowRemoveBtn && config.RemoveFunc != nil {
		removeBtn := widget.NewButton("Remove", config.RemoveFunc)
		removeBtn.Importance = widget.DangerImportance
		powerContainer.Add(removeBtn)
	}
	content.Add(powerContainer)

	content.Add(brightnessLabel)
	content.Add(createSliderWithGradient(brightnessSlider, brightnessBackground))
	content.Add(tempLabel)
	content.Add(createSliderWithGradient(tempSlider, tempBackground))
	content.Add(widget.NewSeparator())

	return content
}

func (a *App) createSyncedControlsWidget(lights []*Keylight) fyne.CanvasObject {
	if len(lights) == 0 {
		return widget.NewLabel("No lights")
	}

	// Use first light as reference
	firstLight := lights[0]
	state := firstLight.GetState()

	// Create list of light names with error indication
	var lightNames []string
	for _, light := range lights {
		displayName := light.Config.DisplayName
		if displayName == "" {
			displayName = light.Hostname
		}
		lightNames = append(lightNames, displayName)
	}

	subheadingText := fmt.Sprintf("Controlling: %s", joinStrings(lightNames, ", "))

	// Create data bindings
	powerBinding := binding.NewBool()
	brightnessBinding := binding.NewFloat()
	temperatureBinding := binding.NewFloat()

	// Set initial values
	powerBinding.Set(state.On == 1)
	brightnessBinding.Set(float64(state.Brightness))
	temperatureBinding.Set(float64(ElgatoToKelvin(state.Temperature)))

	// Define debounced update functions for lights
	powerUpdateFunc := func(power bool) {
		powerState := 0
		if power {
			powerState = 1
		}
		for _, light := range lights {
			s := light.GetState()
			s.On = powerState
			go light.UpdateState(s)
		}
	}

	brightnessUpdateFunc := func(brightness float64) {
		for _, light := range lights {
			s := light.GetState()
			s.Brightness = int(brightness)
			go light.UpdateState(s)
		}
	}

	temperatureUpdateFunc := func(kelvin float64) {
		elgatoTemp := KelvinToElgato(int(kelvin))
		for _, light := range lights {
			s := light.GetState()
			s.Temperature = elgatoTemp
			go light.UpdateState(s)
		}
	}

	// Create controls using reusable component with bindings
	config := KeylightControlsConfig{
		HeaderText:            "All Lights",
		SubheadingText:        subheadingText,
		PowerBinding:          powerBinding,
		BrightnessBinding:     brightnessBinding,
		TemperatureBinding:    temperatureBinding,
		ShowRemoveBtn:         false,
		PowerUpdateFunc:       powerUpdateFunc,
		BrightnessUpdateFunc:  brightnessUpdateFunc,
		TemperatureUpdateFunc: temperatureUpdateFunc,
	}

	return a.createKeylightControls(config)
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func (a *App) createKeylightWidget(light *Keylight) fyne.CanvasObject {
	state := light.GetState()
	config := light.Config

	displayName := config.DisplayName
	if displayName == "" {
		displayName = light.Hostname
	}

	// Check for errors or stale state
	hasError := light.GetError() != nil
	isStale := light.IsStale()
	isNonResponsive := hasError || isStale

	// Handle non-responsive lights with simplified error display
	if isNonResponsive {
		errorMsg := ""
		if hasError {
			errorMsg = fmt.Sprintf("Error: %v", light.GetError())
		} else if isStale {
			errorMsg = "Connection timeout - retrying..."
		}

		powerBtn := widget.NewButtonWithIcon("", loadPowerToggleIcon(), func() {})
		powerBtn.Importance = widget.DangerImportance

		removeBtn := widget.NewButton("Remove", func() {
			serialNumber := light.Config.SerialNumber
			if serialNumber == "" {
				serialNumber = light.Hostname // Fallback for lights without serial numbers
			}
			a.keylights.RemoveKeylight(serialNumber)
		})

		nameLabel := widget.NewLabel(displayName)
		nameLabel.TextStyle = fyne.TextStyle{Bold: true}
		nameLabel.Importance = widget.DangerImportance

		return container.NewVBox(
			container.NewHBox(powerBtn, nameLabel, layout.NewSpacer(), removeBtn),
			widget.NewLabel(errorMsg),
			widget.NewSeparator(),
		)
	}

	// Create data bindings
	powerBinding := binding.NewBool()
	brightnessBinding := binding.NewFloat()
	temperatureBinding := binding.NewFloat()

	// Set initial values
	powerBinding.Set(state.On == 1)
	brightnessBinding.Set(float64(state.Brightness))
	temperatureBinding.Set(float64(ElgatoToKelvin(state.Temperature)))

	// Define debounced update functions for lights
	powerUpdateFunc := func(power bool) {
		powerState := 0
		if power {
			powerState = 1
		}

		// Update this light
		s := light.GetState()
		s.On = powerState
		go light.UpdateState(s)

		// Sync other lights if global sync is enabled
		if a.settings.GlobalSync {
			for _, l := range a.keylights.GetKeylights() {
				if l.Config.SerialNumber != light.Config.SerialNumber {
					ls := l.GetState()
					ls.On = powerState
					go l.UpdateState(ls)
				}
			}
		}
	}

	brightnessUpdateFunc := func(brightness float64) {
		// Update this light
		s := light.GetState()
		s.Brightness = int(brightness)
		go light.UpdateState(s)

		// Sync other lights if global sync is enabled
		if a.settings.GlobalSync {
			for _, l := range a.keylights.GetKeylights() {
				if l.Config.SerialNumber != light.Config.SerialNumber {
					ls := l.GetState()
					ls.Brightness = int(brightness)
					go l.UpdateState(ls)
				}
			}
		}
	}

	temperatureUpdateFunc := func(kelvin float64) {
		elgatoTemp := KelvinToElgato(int(kelvin))

		// Update this light
		s := light.GetState()
		s.Temperature = elgatoTemp
		go light.UpdateState(s)

		// Sync other lights if global sync is enabled
		if a.settings.GlobalSync {
			for _, l := range a.keylights.GetKeylights() {
				if l.Config.SerialNumber != light.Config.SerialNumber {
					ls := l.GetState()
					ls.Temperature = elgatoTemp
					go l.UpdateState(ls)
				}
			}
		}
	}

	// Create controls using reusable component with bindings
	controlsConfig := KeylightControlsConfig{
		HeaderText:            displayName,
		PowerBinding:          powerBinding,
		BrightnessBinding:     brightnessBinding,
		TemperatureBinding:    temperatureBinding,
		ShowRemoveBtn:         false, // No remove button on Home tab
		PowerUpdateFunc:       powerUpdateFunc,
		BrightnessUpdateFunc:  brightnessUpdateFunc,
		TemperatureUpdateFunc: temperatureUpdateFunc,
	}

	return a.createKeylightControls(controlsConfig)
}

// createBrightnessGradient creates a rounded rectangle with brightness gradient colors
func createBrightnessGradient() *canvas.LinearGradient {
	// Create a rounded rectangle with a gradient-like gray color representing brightness range
	// Using a medium gray with good transparency to show behind the slider
	grad := canvas.NewHorizontalGradient(color.RGBA{R: 10, G: 10, B: 10, A: 255}, color.RGBA{R: 250, G: 250, B: 250, A: 255})
	return grad
}

// createTemperatureGradient creates a rounded rectangle with temperature gradient colors
func createTemperatureGradient() *canvas.LinearGradient {
	// Create a rounded rectangle with a warm amber color representing temperature range
	// Color represents the middle of the temperature range (cool blue to warm orange)
	grad := canvas.NewHorizontalGradient(color.RGBA{R: 127, G: 127, B: 250, A: 255}, color.RGBA{R: 250, G: 200, B: 180, A: 255})
	return grad
}

// createSliderWithGradient creates a slider with a rounded gradient background that fills the entire slider area
func createSliderWithGradient(slider *widget.Slider, background *canvas.LinearGradient) *fyne.Container {
	background.SetMinSize(fyne.NewSize(slider.Size().Width, 5))
	paddedBackground := container.NewVBox(background, layout.NewSpacer())
	// Use stack layout to layer the background behind the slider
	// The stack container will automatically size both elements to fill the available space
	sliderContainer := container.NewStack(paddedBackground, slider)

	return sliderContainer
}

// addGroupBasedControls adds group-based sync controls to the container
func (a *App) addGroupBasedControls(container *fyne.Container, allLights []*Keylight) {
	// Track which lights are in groups
	lightsInGroups := make(map[string]bool)

	// Add controls for each group
	for _, group := range a.settings.Groups {
		groupLights := []*Keylight{}

		// Get lights in this group using efficient lookup
		groupLights = a.keylights.GetKeylightsByIDs(group.LightIDs)

		// Mark these lights as being in groups
		for _, lightID := range group.LightIDs {
			lightsInGroups[lightID] = true
		}

		// Only show group controls if there are lights in the group
		if len(groupLights) > 0 {
			groupControls := a.createGroupSyncedControlsWidget(group.Name, groupLights)
			container.Add(groupControls)
		}
	}

	// Add controls for ungrouped lights
	ungroupedLights := []*Keylight{}
	for _, light := range allLights {
		serialNumber := light.Config.SerialNumber
		if serialNumber == "" {
			serialNumber = light.Hostname // Fallback for lights without serial numbers
		}
		if !lightsInGroups[serialNumber] {
			ungroupedLights = append(ungroupedLights, light)
		}
	}

	// Show ungrouped lights with individual controls (each has its own heading)
	if len(ungroupedLights) > 0 {
		// Add individual controls for each ungrouped light
		// Each createKeylightWidget includes its own name heading
		for _, light := range ungroupedLights {
			container.Add(a.createKeylightWidget(light))
		}
	}
}

// createGroupSyncedControlsWidget creates synced controls for a specific group
func (a *App) createGroupSyncedControlsWidget(groupName string, lights []*Keylight) fyne.CanvasObject {
	if len(lights) == 0 {
		return widget.NewLabel("No lights")
	}

	// Use first light as reference for initial state
	firstLight := lights[0]
	state := firstLight.GetState()

	// Create list of light names
	var lightNames []string
	for _, light := range lights {
		displayName := light.Config.DisplayName
		if displayName == "" {
			displayName = light.Hostname
		}
		lightNames = append(lightNames, displayName)
	}

	subheadingText := fmt.Sprintf("Controlling: %s", joinStrings(lightNames, ", "))

	// Create data bindings
	powerBinding := binding.NewBool()
	brightnessBinding := binding.NewFloat()
	temperatureBinding := binding.NewFloat()

	// Set initial values
	powerBinding.Set(state.On == 1)
	brightnessBinding.Set(float64(state.Brightness))
	temperatureBinding.Set(float64(ElgatoToKelvin(state.Temperature)))

	// Define debounced update functions for lights
	powerUpdateFunc := func(power bool) {
		powerState := 0
		if power {
			powerState = 1
		}
		for _, light := range lights {
			s := light.GetState()
			s.On = powerState
			go light.UpdateState(s)
		}
	}

	brightnessUpdateFunc := func(brightness float64) {
		for _, light := range lights {
			s := light.GetState()
			s.Brightness = int(brightness)
			go light.UpdateState(s)
		}
	}

	temperatureUpdateFunc := func(kelvin float64) {
		elgatoTemp := KelvinToElgato(int(kelvin))
		for _, light := range lights {
			s := light.GetState()
			s.Temperature = elgatoTemp
			go light.UpdateState(s)
		}
	}

	// Create controls using reusable component with bindings
	config := KeylightControlsConfig{
		HeaderText:            groupName,
		SubheadingText:        subheadingText,
		PowerBinding:          powerBinding,
		BrightnessBinding:     brightnessBinding,
		TemperatureBinding:    temperatureBinding,
		ShowRemoveBtn:         false,
		PowerUpdateFunc:       powerUpdateFunc,
		BrightnessUpdateFunc:  brightnessUpdateFunc,
		TemperatureUpdateFunc: temperatureUpdateFunc,
	}

	return a.createKeylightControls(config)
}
