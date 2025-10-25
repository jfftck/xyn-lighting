package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
)

type LightGroup struct {
	Name     string   `json:"name"`
	LightIDs []string `json:"lightIds"` // Serial numbers of lights in this group
}

type Settings struct {
	GlobalSync  bool         `json:"globalSync"`
	Groups      []LightGroup `json:"groups"`
	ActiveGroup string       `json:"activeGroup"` // Name of currently active group for sync
	app         fyne.App
	callbacks   []func()

	// Modern settings schema integration
	schema *SettingsSchema
}

func LoadSettings(app fyne.App) *Settings {
	s := &Settings{
		app:       app,
		callbacks: []func(){},
	}

	// Initialize modern settings schema first
	s.schema = NewSettingsSchema(app)

	// Load groups from schema or migrate from legacy format
	groupsData := s.schema.GetGroupsData()
	if groupsData != "" {
		// Load from new format
		json.Unmarshal([]byte(groupsData), &s.Groups)
	} else {
		// Try to migrate from legacy format
		legacyData := app.Preferences().String("settings")
		if legacyData != "" {
			var legacySettings struct {
				Groups []LightGroup `json:"groups"`
			}
			if json.Unmarshal([]byte(legacyData), &legacySettings) == nil {
				s.Groups = legacySettings.Groups
				s.saveGroupsToSchema()
			}
		}
	}

	// Sync current values from schema
	s.GlobalSync = s.schema.GetGlobalSync()
	s.ActiveGroup = s.schema.GetActiveGroup()

	// Listen for schema changes and update local values
	s.schema.GlobalSyncBinding().AddListener(binding.NewDataListener(func() {
		if val, err := s.schema.GlobalSyncBinding().Get(); err == nil {
			s.GlobalSync = val
			s.notifyChange()
		}
	}))

	s.schema.ActiveGroupBinding().AddListener(binding.NewDataListener(func() {
		if val, err := s.schema.ActiveGroupBinding().Get(); err == nil {
			s.ActiveGroup = val
			s.notifyChange()
		}
	}))

	return s
}

func (s *Settings) Save() {
	// Log settings before saving
	logSettings(s)

	// Save groups to schema (which automatically persists to preferences)
	s.saveGroupsToSchema()
}

func (s *Settings) saveGroupsToSchema() {
	debugLog("[SETTINGS SAVE] Persisting settings to schema\n")
	if data, err := json.Marshal(s.Groups); err == nil {
		s.schema.SetGroupsData(string(data))
		debugLog("[SETTINGS SAVE] Groups data saved: %s\n", string(data))
	} else {
		debugLog("[SETTINGS SAVE] Failed to marshal groups: %v\n", err)
	}
}

// Data binding accessors (delegate to schema)
func (s *Settings) GlobalSyncBinding() binding.Bool {
	return s.schema.GlobalSyncBinding()
}

func (s *Settings) ActiveGroupBinding() binding.String {
	return s.schema.ActiveGroupBinding()
}

func (s *Settings) SetGlobalSync(enabled bool) {
	s.GlobalSync = enabled
	s.schema.SetGlobalSync(enabled) // Update schema binding (automatically persists)
	s.notifyChange()
}

func (s *Settings) SetActiveGroup(groupName string) {
	s.ActiveGroup = groupName
	s.schema.SetActiveGroup(groupName) // Update schema binding (automatically persists)
	s.notifyChange()
}

func (s *Settings) CreateGroup(name string) error {
	// Check if name is valid (not "all" case insensitive)
	if name == "" {
		return fmt.Errorf("group name cannot be empty")
	}

	lowerName := strings.ToLower(name)
	if lowerName == "all" {
		return fmt.Errorf("'all' is a reserved group name")
	}

	// Check if group already exists
	for _, group := range s.Groups {
		if strings.ToLower(group.Name) == lowerName {
			return fmt.Errorf("group '%s' already exists", name)
		}
	}

	s.Groups = append(s.Groups, LightGroup{
		Name:     name,
		LightIDs: []string{},
	})
	s.Save()
	s.notifyChange()
	return nil
}

func (s *Settings) RenameGroup(oldName, newName string) error {
	if newName == "" {
		return fmt.Errorf("group name cannot be empty")
	}

	lowerNewName := strings.ToLower(newName)
	if lowerNewName == "all" {
		return fmt.Errorf("'all' is a reserved group name")
	}

	// Find the group to rename
	groupIndex := -1
	for i, group := range s.Groups {
		if group.Name == oldName {
			groupIndex = i
			break
		}
	}

	if groupIndex == -1 {
		return fmt.Errorf("group '%s' not found", oldName)
	}

	// Check if new name already exists
	for i, group := range s.Groups {
		if i != groupIndex && strings.ToLower(group.Name) == lowerNewName {
			return fmt.Errorf("group '%s' already exists", newName)
		}
	}

	s.Groups[groupIndex].Name = newName

	// Update active group if it was the renamed one
	if s.ActiveGroup == oldName {
		s.ActiveGroup = newName
	}

	s.Save()
	s.notifyChange()
	return nil
}

func (s *Settings) DeleteGroup(name string) {
	for i, group := range s.Groups {
		if group.Name == name {
			s.Groups = append(s.Groups[:i], s.Groups[i+1:]...)

			// Clear active group if it was deleted
			if s.ActiveGroup == name {
				s.ActiveGroup = ""
			}

			s.Save()
			s.notifyChange()
			break
		}
	}
}

func (s *Settings) AddLightToGroup(groupName, lightID string) {
	for i, group := range s.Groups {
		if group.Name == groupName {
			// Check if light is already in group
			for _, id := range group.LightIDs {
				if id == lightID {
					return // Already in group
				}
			}
			s.Groups[i].LightIDs = append(s.Groups[i].LightIDs, lightID)
			s.Save()
			s.notifyChange()
			break
		}
	}
}

func (s *Settings) RemoveLightFromGroup(groupName, lightID string) {
	for i, group := range s.Groups {
		if group.Name == groupName {
			for j, id := range group.LightIDs {
				if id == lightID {
					s.Groups[i].LightIDs = append(group.LightIDs[:j], group.LightIDs[j+1:]...)
					s.Save()
					s.notifyChange()
					return
				}
			}
			break
		}
	}
}

func (s *Settings) GetGroup(name string) *LightGroup {
	for i, group := range s.Groups {
		if group.Name == name {
			return &s.Groups[i]
		}
	}
	return nil
}

func (s *Settings) GetLightsInActiveGroup(allLights []*Keylight) []*Keylight {
	if s.ActiveGroup == "" || len(s.Groups) == 0 {
		return allLights // Return all lights if no active group
	}

	group := s.GetGroup(s.ActiveGroup)
	if group == nil {
		return allLights
	}

	var groupLights []*Keylight
	for _, light := range allLights {
		for _, lightID := range group.LightIDs {
			if light.Config.SerialNumber == lightID {
				groupLights = append(groupLights, light)
				break
			}
		}
	}

	return groupLights
}

func (s *Settings) HasGroups() bool {
	return len(s.Groups) > 0
}

// RemoveLightFromAllGroups removes a light from all groups when it's deleted
func (s *Settings) RemoveLightFromAllGroups(lightID string) {
	changed := false
	for i := range s.Groups {
		for j, id := range s.Groups[i].LightIDs {
			if id == lightID {
				s.Groups[i].LightIDs = append(s.Groups[i].LightIDs[:j], s.Groups[i].LightIDs[j+1:]...)
				changed = true
				debugLog("[GROUP CLEANUP] Removed light %s from group %s\n", lightID, s.Groups[i].Name)
				break // Only one instance per group
			}
		}
	}

	if changed {
		s.Save()
		s.notifyChange()
	}
}

func (s *Settings) AddChangeCallback(cb func()) {
	s.callbacks = append(s.callbacks, cb)
}

func (s *Settings) notifyChange() {
	for _, cb := range s.callbacks {
		cb()
	}
}
