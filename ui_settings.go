package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (a *App) createSettingsView() fyne.CanvasObject {
	// Sync settings section
	var syncCheck *widget.Check
	var syncDesc *widget.Label

	// Track edit mode state globally
	var editModeCount int

	updateSyncUI := func() {
		// Sync is always available now - works with all lights
		syncCheck.SetText("Sync light controls")

		// Disable sync controls when any group is in edit mode
		if editModeCount > 0 {
			syncCheck.Disable()
			syncDesc.SetText("Sync disabled while editing groups.")
		} else {
			syncCheck.Enable()
			syncDesc.SetText("All light controls move in sync.")
		}
	}

	syncCheck = widget.NewCheckWithData("Sync light controls", a.settings.GlobalSyncBinding())

	syncDesc = widget.NewLabel("All controls move in sync.")
	syncDesc.Wrapping = fyne.TextWrapWord

	updateSyncUI()

	// Key Lights management section with tabs
	lightsHeader := widget.NewLabel("Key Lights")
	lightsHeader.TextStyle = fyne.TextStyle{Bold: true}

	// Refresh button for scanning lights
	var refreshBtn *widget.Button
	refreshBtn = widget.NewButtonWithIcon("Scan for Lights", theme.ViewRefreshIcon(), func() {
		refreshBtn.Disable()
		refreshBtn.SetText("Scanning...")
		go func() {
			a.keylights.Scan()
			refreshBtn.Enable()
			refreshBtn.SetText("Scan for Lights")
		}()
	})

	// Create tabs container
	var tabContainer *container.AppTabs

	// Flag to prevent tab rebuilds during edit mode operations
	var suppressTabUpdates bool

	// Track existing tabs to avoid unnecessary rebuilds
	var existingTabs map[string]*container.TabItem
	var allTabContent *fyne.Container

	// Function to update just the "All" tab content
	var updateAllTab func()
	updateAllTab = func() {
		if allTabContent == nil {
			return
		}

		// Clear existing content using RemoveAll instead of replacing Objects
		allTabContent.RemoveAll()
		lights := a.keylights.GetKeylights()

		if len(lights) == 0 {
			allTabContent.Add(widget.NewLabel("No key lights configured"))
		} else {
			for _, light := range lights {
				allTabContent.Add(a.createLightRow(light, "All"))
			}
		}
	}

	// Function to refresh home tab when group membership changes
	var refreshHomeTab func()
	refreshHomeTab = func() {
		// Trigger home tab update by calling a dummy settings operation
		// This will trigger the change callbacks without rebuilding settings tabs
		go func() {
			// Use a small delay to ensure settings changes are processed
			time.Sleep(50 * time.Millisecond)
			fyne.Do(func() {
				// Trigger change notification by calling Save() which calls notifyChange()
				a.settings.Save()
			})
		}()
	}

	// Declare updateTabs function with smart tab management
	var updateTabs func()
	updateTabs = func() {
		if suppressTabUpdates {
			return
		}
		if tabContainer == nil {
			tabContainer = container.NewAppTabs()
			existingTabs = make(map[string]*container.TabItem)
		}

		lights := a.keylights.GetKeylights()

		// Create or update "All" tab (always first)
		if existingTabs["All"] == nil {
			allTabContent = container.NewVBox()
			allScroll := container.NewVScroll(allTabContent)
			allTab := container.NewTabItem("All", allScroll)
			tabContainer.Append(allTab)
			existingTabs["All"] = allTab
		}
		updateAllTab()

		// Get current group names and sort them alphabetically
		var currentGroups []string
		for _, group := range a.settings.Groups {
			currentGroups = append(currentGroups, group.Name)
		}
		sort.Strings(currentGroups)

		// Remove tabs for deleted groups
		for tabName, tab := range existingTabs {
			if tabName == "All" {
				continue // Never remove "All" tab
			}

			found := false
			for _, groupName := range currentGroups {
				if groupName == tabName {
					found = true
					break
				}
			}

			if !found {
				// Find the index of the tab to remove
				for i, item := range tabContainer.Items {
					if item == tab {
						tabContainer.RemoveIndex(i)
						break
					}
				}
				delete(existingTabs, tabName)
			}
		}

		// Add new tabs for new groups (in alphabetical order)
		for _, groupName := range currentGroups {
			if existingTabs[groupName] == nil {
				group := a.settings.GetGroup(groupName)
				if group != nil {
					groupContainer := a.createGroupTab(*group, lights, updateTabs, &suppressTabUpdates, refreshHomeTab, &editModeCount, updateSyncUI)
					groupScroll := container.NewVScroll(groupContainer)
					groupTab := container.NewTabItem(group.Name, groupScroll)
					tabContainer.Append(groupTab)
					existingTabs[groupName] = groupTab
				}
			}
		}

		// Note: Individual group tab content updates are handled by their own refresh mechanisms
		// This avoids unnecessary rebuilds while keeping content current

		updateSyncUI()
	}

	// Create Group button
	createGroupBtn := widget.NewButtonWithIcon("Create Group", theme.FolderNewIcon(), func() {
		a.showCreateGroupDialog(updateTabs)
	})

	// Add Light button
	addLightBtn := widget.NewButtonWithIcon("Add Light", theme.ContentAddIcon(), func() {
		a.showAddLightDialog(updateTabs)
	})

	// Initial update
	updateTabs()

	// Listen for config changes and settings changes
	a.keylights.AddConfigChangeCallback(func() {
		fyne.Do(updateTabs)
	})
	a.settings.AddChangeCallback(func() {
		fyne.Do(updateTabs)
	})

	versionLabel := widget.NewLabel("XynLighting v1.0.0")

	// Create top section with settings
	topSection := container.NewVBox(
		syncCheck,
		syncDesc,
		widget.NewSeparator(),
		container.NewHBox(lightsHeader, layout.NewSpacer(), addLightBtn, createGroupBtn, refreshBtn),
	)

	// Use border layout to make tabs stretch to bottom
	return container.NewBorder(
		topSection,
		versionLabel,
		nil,
		nil,
		tabContainer,
	)
}

// showCreateGroupDialog shows a dialog to create a new group
func (a *App) showCreateGroupDialog(onUpdate func()) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Enter group name")

	createBtn := widget.NewButton("Create", nil)
	cancelBtn := widget.NewButton("Cancel", nil)

	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Create New Group"),
			widget.NewForm(
				widget.NewFormItem("Group Name", entry),
			),
			container.NewHBox(cancelBtn, createBtn),
		),
		a.window.Canvas(),
	)

	createBtn.OnTapped = func() {
		name := entry.Text
		if name == "" {
			return
		}

		err := a.settings.CreateGroup(name)
		if err != nil {
			a.showErrorDialog("Create Group Error", err.Error())
			return
		}

		dialog.Hide()
		onUpdate()
	}

	cancelBtn.OnTapped = func() {
		dialog.Hide()
	}

	dialog.Resize(fyne.NewSize(300, 150))
	dialog.Show()
}

// showDeleteGroupDialog shows a confirmation dialog to delete a group
func (a *App) showDeleteGroupDialog(groupName string, onUpdate func()) {
	cancelBtn := widget.NewButton("Cancel", nil)
	deleteBtn := widget.NewButton("Delete", nil)
	deleteBtn.Importance = widget.DangerImportance

	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Delete Group"),
			widget.NewLabel("Are you sure you want to delete the group '"+groupName+"'?"),
			container.NewHBox(cancelBtn, deleteBtn),
		),
		a.window.Canvas(),
	)

	cancelBtn.OnTapped = func() {
		dialog.Hide()
	}

	deleteBtn.OnTapped = func() {
		a.settings.DeleteGroup(groupName)
		dialog.Hide()
		onUpdate()
	}

	dialog.Resize(fyne.NewSize(300, 150))
	dialog.Show()
}

// showErrorDialog shows an error message dialog
func (a *App) showErrorDialog(title, message string) {
	okBtn := widget.NewButton("OK", nil)

	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel(title),
			widget.NewLabel(message),
			okBtn,
		),
		a.window.Canvas(),
	)

	okBtn.OnTapped = func() {
		dialog.Hide()
	}

	dialog.Resize(fyne.NewSize(300, 150))
	dialog.Show()
}

// showAddLightDialog shows a dialog to manually add a light by IP address
func (a *App) showAddLightDialog(onUpdate func()) {
	ipEntry := widget.NewEntry()
	ipEntry.SetPlaceHolder("192.168.1.100")

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("My Key Light (optional)")

	addBtn := widget.NewButton("Add Light", nil)
	cancelBtn := widget.NewButton("Cancel", nil)
	wifiBtn := widget.NewButton("WiFi Setup Help", nil)

	// Instructions text
	instructions := widget.NewRichTextFromMarkdown(`
**Adding a Key Light Manually**

1. **Find the IP address** of your Key Light:
   - Check your router's admin panel for connected devices
   - Look for devices named "Elgato Key Light" or similar
   - The IP address will be something like 192.168.1.100

2. **Enter the IP address** in the field above

3. **Optional**: Give your light a custom name

4. **For WiFi setup**, click "WiFi Setup Help" below

**Troubleshooting:**
- Make sure the light is powered on and connected to your network
- Ensure your computer and the light are on the same network
- Try scanning first - manual add is only needed if scanning doesn't find the light
`)
	instructions.Wrapping = fyne.TextWrapWord

	scrollableInstructions := container.NewVScroll(instructions)
	scrollableInstructions.SetMinSize(fyne.NewSize(500, 200))

	dialog := widget.NewModalPopUp(
		container.NewBorder(
			widget.NewLabel("Add Key Light Manually"),
			container.NewHBox(cancelBtn, wifiBtn, addBtn),
			nil, nil,
			container.NewVBox(
				widget.NewForm(
					widget.NewFormItem("IP Address", ipEntry),
					widget.NewFormItem("Name (optional)", nameEntry),
				),
				widget.NewSeparator(),
				scrollableInstructions,
			),
		),
		a.window.Canvas(),
	)

	addBtn.OnTapped = func() {
		ip := ipEntry.Text
		if ip == "" {
			a.showErrorDialog("Add Light Error", "Please enter an IP address")
			return
		}

		// Validate IP format (basic check)
		if !isValidIP(ip) {
			a.showErrorDialog("Add Light Error", "Please enter a valid IP address (e.g., 192.168.1.100)")
			return
		}

		name := nameEntry.Text
		if name == "" {
			name = ip // Use IP as default name
		}

		// Try to add the light
		go func() {
			err := a.keylights.AddLightByIP(ip, name)
			if err != nil {
				a.showErrorDialog("Add Light Error", fmt.Sprintf("Failed to add light: %v", err))
			} else {
				onUpdate()
			}
		}()

		dialog.Hide()
	}

	cancelBtn.OnTapped = func() {
		dialog.Hide()
	}

	wifiBtn.OnTapped = func() {
		a.showWiFiSetupDialog()
	}

	dialog.Resize(fyne.NewSize(600, 500))
	dialog.Show()
}

// showWiFiSetupDialog shows instructions for setting up WiFi on Key Lights
func (a *App) showWiFiSetupDialog() {
	wifiInstructions := widget.NewRichTextFromMarkdown(`
# Key Light WiFi Setup Instructions

## For Elgato Key Light Air (Wireless)

### Initial Setup:
1. **Download the Elgato Control Center** app on your phone
2. **Power on** your Key Light Air
3. **Press and hold** the power button on the back for 3 seconds until it blinks blue
4. **Open the Elgato app** and follow the setup wizard
5. **Connect the light** to your WiFi network through the app

### If Already Set Up:
1. **Find the light's IP** in your router settings or Elgato app
2. **Use that IP** in the "Add Light" dialog

## For Elgato Key Light (Wired)

### Ethernet Connection:
1. **Connect** the Key Light to your router with an Ethernet cable
2. **Power on** the light
3. **Check your router** for the assigned IP address
4. **Use that IP** in the "Add Light" dialog

## Network Requirements

- **Same Network**: Your computer and Key Light must be on the same WiFi network
- **Port Access**: Ensure port 9123 is not blocked by your firewall
- **Network Discovery**: Some routers block device discovery - manual IP entry bypasses this

## Troubleshooting

### Light Not Found:
- Restart the Key Light (unplug for 10 seconds)
- Restart your router
- Check if the light appears in the Elgato Control Center app

### Connection Issues:
- Verify the IP address is correct
- Try pinging the IP from your computer
- Temporarily disable firewall/antivirus

### WiFi Problems:
- Move the light closer to your router
- Check WiFi signal strength in the Elgato app
- Try connecting to a 2.4GHz network instead of 5GHz

**Need more help?** Visit: https://help.elgato.com/hc/en-us/categories/360002375212-Key-Light

## Alternative manual setup method

If you don't have access to an official Control Center app (on an iOS, Android, macOS, or Windows device with Wi-Fi), there is a manual, browser-based method. This process still requires a computer with a Wi-Fi adapter. 

- Perform a Wi-Fi reset on your Key Light by holding the power switch in position 'II' for 10 seconds until it blinks 3 times.
- Connect to the Key Light's ad-hoc Wi-Fi network from your computer's Wi-Fi settings.
- Navigate to the local setup page by pasting this address into your browser: http://192.168.62.1:9123/.
- Enter your home Wi-Fi network name (SSID) and password on the Key Light's configuration page and click "Connect".
- Reconnect your computer to your home Wi-Fi network. The Key Light should now be connected.
`)

	okBtn := widget.NewButton("Close", nil)

	scrollableWifi := container.NewVScroll(wifiInstructions)

	wifiDialog := widget.NewModalPopUp(
		container.NewBorder(
			widget.NewLabel("WiFi Setup Instructions"),
			okBtn,
			nil, nil,
			scrollableWifi,
		),
		a.window.Canvas(),
	)

	okBtn.OnTapped = func() {
		wifiDialog.Hide()
	}

	wifiDialog.Resize(fyne.NewSize(700, 600))
	wifiDialog.Show()
}

// isValidIP performs basic IP address validation
func isValidIP(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}

	for _, part := range parts {
		if len(part) == 0 || len(part) > 3 {
			return false
		}

		num := 0
		for _, char := range part {
			if char < '0' || char > '9' {
				return false
			}
			num = num*10 + int(char-'0')
		}

		if num > 255 {
			return false
		}
	}

	return true
}

// createLightRow creates a light row widget (same style for All tab and group tabs)
func (a *App) createLightRow(light *Keylight, groupName string) *fyne.Container {
	displayName := light.Config.DisplayName
	if displayName == "" {
		displayName = light.Hostname
	}

	// Editable name entry with confirm/cancel
	originalName := displayName
	nameEntry := widget.NewEntry()
	nameEntry.SetText(displayName)

	// Declare buttons first
	var saveBtn, cancelBtn *widget.Button

	// Create buttons with callbacks
	saveBtn = widget.NewButtonWithIcon("", theme.ConfirmIcon(), func() {
		newName := nameEntry.Text
		oldName := light.Config.DisplayName
		light.mu.Lock()
		light.Config.DisplayName = newName
		light.mu.Unlock()
		debugLog("[NAME CHANGE] %s (serial: %s): '%s' -> '%s'\n", light.Hostname, light.Config.SerialNumber, oldName, newName)
		a.keylights.saveCachedKeylights()
		a.keylights.notifyConfigChange()

		// Hide buttons after save
		saveBtn.Hide()
		cancelBtn.Hide()
	})
	saveBtn.Hide()

	cancelBtn = widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		nameEntry.SetText(originalName)
		saveBtn.Hide()
		cancelBtn.Hide()
	})
	cancelBtn.Hide()

	// Show save/cancel buttons when text changes
	nameEntry.OnChanged = func(text string) {
		if text != originalName {
			saveBtn.Show()
			cancelBtn.Show()
		} else {
			saveBtn.Hide()
			cancelBtn.Hide()
		}
	}

	// Identify button to make light blink (with debouncing)
	var identifyBtn *widget.Button
	identifyBtn = widget.NewButtonWithIcon("", theme.InfoIcon(), func(l *Keylight) func() {
		return func() {
			// Disable button to prevent multiple clicks
			identifyBtn.Disable()
			originalIcon := identifyBtn.Icon
			identifyBtn.SetIcon(theme.MediaPlayIcon()) // Show "active" icon

			go func() {
				err := l.Identify()
				if err != nil {
					debugLog("[IDENTIFY] Failed to identify %s: %v\n", l.Hostname, err)
				} else {
					debugLog("[IDENTIFY] Identified %s\n", l.Hostname)
				}

				// Re-enable button after 3 seconds (identify effect duration + buffer)
				time.AfterFunc(3*time.Second, func() {
					identifyBtn.Enable()
					identifyBtn.SetIcon(originalIcon)
				})
			}()
		}
	}(light))
	identifyBtn.Importance = widget.MediumImportance

	// Different actions based on tab
	var actionBtn *widget.Button
	if groupName == "All" {
		// Remove button for "All" tab
		actionBtn = widget.NewButtonWithIcon("", theme.DeleteIcon(), func(serialNumber string) func() {
			return func() {
				a.keylights.RemoveKeylight(serialNumber)
			}
		}(func() string {
			if light.Config.SerialNumber != "" {
				return light.Config.SerialNumber
			}
			return light.Hostname // Fallback
		}()))
		actionBtn.Importance = widget.LowImportance
	} else {
		// Remove from group button for group tabs
		actionBtn = widget.NewButtonWithIcon("", theme.ContentRemoveIcon(), func(serialNumber, group string) func() {
			return func() {
				a.settings.RemoveLightFromGroup(group, serialNumber)
			}
		}(func() string {
			if light.Config.SerialNumber != "" {
				return light.Config.SerialNumber
			}
			return light.Hostname // Fallback
		}(), groupName))
		actionBtn.Importance = widget.MediumImportance
	}

	lightRow := container.NewBorder(
		nil,
		nil,
		nil,
		container.NewHBox(saveBtn, cancelBtn, identifyBtn, createCustomSpacer(), actionBtn),
		nameEntry, // Center element fills remaining space
	)
	return lightRow
}

// createGroupTab creates a simple group tab with just light names and edit mode
func (a *App) createGroupTab(group LightGroup, allLights []*Keylight, updateTabs func(), suppressTabUpdates *bool, refreshHomeTab func(), editModeCount *int, updateSyncUI func()) *fyne.Container {
	groupContainer := container.NewVBox()

	// Track edit mode state and temporary changes
	var isEditMode bool
	var editModeBtn *widget.Button
	var deleteGroupBtn *widget.Button
	var tempGroupLights map[string]bool // Temporary storage for edit mode changes

	// Create editable group name header (same style as light names in "All" tab)
	originalGroupName := group.Name
	groupNameEntry := widget.NewEntry()
	groupNameEntry.SetText(group.Name)

	// Declare name edit buttons
	var saveGroupBtn, cancelGroupBtn *widget.Button

	// Create name edit buttons with callbacks
	saveGroupBtn = widget.NewButtonWithIcon("", theme.ConfirmIcon(), func() {
		newName := groupNameEntry.Text
		if newName != "" && newName != originalGroupName {
			err := a.settings.RenameGroup(originalGroupName, newName)
			if err != nil {
				a.showErrorDialog("Rename Error", err.Error())
				groupNameEntry.SetText(originalGroupName) // Reset on error
				return
			}
		}

		// Hide buttons after save
		saveGroupBtn.Hide()
		cancelGroupBtn.Hide()
		updateTabs() // Refresh tabs to show new name
	})
	saveGroupBtn.Hide()

	cancelGroupBtn = widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		groupNameEntry.SetText(originalGroupName)
		saveGroupBtn.Hide()
		cancelGroupBtn.Hide()
	})
	cancelGroupBtn.Hide()

	// Show save/cancel buttons when text changes
	groupNameEntry.OnChanged = func(text string) {
		if text != originalGroupName {
			saveGroupBtn.Show()
			cancelGroupBtn.Show()
		} else {
			saveGroupBtn.Hide()
			cancelGroupBtn.Hide()
		}
	}

	// Delete group button (same style as light delete buttons)
	deleteGroupBtn = widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		a.showDeleteGroupDialog(group.Name, updateTabs)
	})
	deleteGroupBtn.Importance = widget.LowImportance

	// Edit mode button (replaces add button)
	editModeBtn = widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), nil)

	// Create group header row (same style as light rows)
	groupHeader := container.NewBorder(
		nil, nil, nil,
		container.NewHBox(saveGroupBtn, cancelGroupBtn, editModeBtn, createCustomSpacer(), deleteGroupBtn),
		groupNameEntry, // Center element fills remaining space
	)
	groupContainer.Add(groupHeader)
	groupContainer.Add(widget.NewSeparator())

	// Container for the lights list (will be rebuilt when edit mode changes)
	lightsListContainer := container.NewVBox()
	groupContainer.Add(lightsListContainer)

	// Function to rebuild the lights list based on edit mode
	rebuildLightsList := func() {
		// Clear existing content using RemoveAll instead of replacing Objects
		lightsListContainer.RemoveAll()

		if isEditMode {
			// Edit mode: Show all lights with checkboxes
			lightsListContainer.Add(widget.NewLabel("Select lights for this group:"))
			lightsListContainer.Add(widget.NewSeparator())

			// Sort all lights alphabetically
			sortedLights := make([]*Keylight, len(allLights))
			copy(sortedLights, allLights)
			sort.Slice(sortedLights, func(i, j int) bool {
				nameI := sortedLights[i].Config.DisplayName
				if nameI == "" {
					nameI = sortedLights[i].Hostname
				}
				nameJ := sortedLights[j].Config.DisplayName
				if nameJ == "" {
					nameJ = sortedLights[j].Hostname
				}
				return strings.ToLower(nameI) < strings.ToLower(nameJ)
			})

			// Create checkboxes for all lights
			for _, light := range sortedLights {
				displayName := light.Config.DisplayName
				if displayName == "" {
					displayName = light.Hostname
				}

				serialNumber := light.Config.SerialNumber
				if serialNumber == "" {
					serialNumber = light.Hostname // Fallback
				}

				isChecked := tempGroupLights[serialNumber]
				checkbox := widget.NewCheck(displayName, func(lightID string) func(bool) {
					return func(checked bool) {
						// Store changes temporarily - don't update settings immediately
						tempGroupLights[lightID] = checked
					}
				}(serialNumber))
				checkbox.Checked = isChecked

				lightsListContainer.Add(checkbox)
			}
		} else {
			// Normal mode: Show only light names (no controls - use "All" tab for that)
			// Use efficient lookup from the main keylight map
			groupLights := a.keylights.GetKeylightsByIDs(group.LightIDs)

			// Sort group lights alphabetically
			sort.Slice(groupLights, func(i, j int) bool {
				nameI := groupLights[i].Config.DisplayName
				if nameI == "" {
					nameI = groupLights[i].Hostname
				}
				nameJ := groupLights[j].Config.DisplayName
				if nameJ == "" {
					nameJ = groupLights[j].Hostname
				}
				return strings.ToLower(nameI) < strings.ToLower(nameJ)
			})

			if len(groupLights) == 0 {
				lightsListContainer.Add(widget.NewLabel("No lights in this group"))
				lightsListContainer.Add(widget.NewLabel("Use the edit button above to add lights."))
			} else {
				for _, light := range groupLights {
					displayName := light.Config.DisplayName
					if displayName == "" {
						displayName = light.Hostname
					}

					// Just show the light name as a simple label
					lightLabel := widget.NewLabel(displayName)
					lightsListContainer.Add(lightLabel)
				}
			}
		}

		lightsListContainer.Refresh()
	}

	// Set up edit mode button callback
	editModeBtn.OnTapped = func() {
		if isEditMode {
			// Exiting edit mode - suppress tab updates during changes
			*suppressTabUpdates = true

			// Apply changes
			// First, remove all lights from group
			currentGroup := a.settings.GetGroup(group.Name)
			if currentGroup != nil {
				for _, lightID := range currentGroup.LightIDs {
					a.settings.RemoveLightFromGroup(group.Name, lightID)
				}
			}

			// Then add back the selected lights
			for lightID, isSelected := range tempGroupLights {
				if isSelected {
					a.settings.AddLightToGroup(group.Name, lightID)
				}
			}

			// Update the group reference for next time
			updatedGroup := a.settings.GetGroup(group.Name)
			if updatedGroup != nil {
				group = *updatedGroup
			}

			// Re-enable tab updates
			*suppressTabUpdates = false

			// Refresh home tab to show updated group membership
			refreshHomeTab()
		} else {
			// Entering edit mode - clear and reuse temporary storage
			if tempGroupLights == nil {
				tempGroupLights = make(map[string]bool)
			} else {
				// Clear existing map instead of creating new one
				for k := range tempGroupLights {
					delete(tempGroupLights, k)
				}
			}
			for _, lightID := range group.LightIDs {
				tempGroupLights[lightID] = true
			}
		}

		isEditMode = !isEditMode
		if isEditMode {
			editModeBtn.SetIcon(theme.ConfirmIcon())
			*editModeCount++
		} else {
			editModeBtn.SetIcon(theme.DocumentCreateIcon())
			*editModeCount--
		}
		updateSyncUI() // Update sync controls based on edit mode state
		rebuildLightsList()
	}

	// Initial build of lights list
	rebuildLightsList()

	return groupContainer
}

func createCustomSpacer() *fyne.Container {
	seperator := container.New(layout.NewHBoxLayout())
	seperator.Resize(fyne.NewSize(40, 0))

	return seperator
}
