package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// SettingsSchema defines the structure for application settings using Fyne's modern approach
type SettingsSchema struct {
	app fyne.App

	// Core settings bindings
	globalSync  binding.Bool
	activeGroup binding.String

	// Groups data binding (for complex data)
	groupsData binding.String

	// Settings metadata
	metadata map[string]any
}

// NewSettingsSchema creates a new settings schema with data bindings
func NewSettingsSchema(app fyne.App) *SettingsSchema {
	schema := &SettingsSchema{
		app:      app,
		metadata: make(map[string]interface{}),
	}

	// Initialize bindings with values from preferences
	schema.globalSync = binding.BindPreferenceBool("globalSync", app.Preferences())
	schema.activeGroup = binding.BindPreferenceString("activeGroup", app.Preferences())
	schema.groupsData = binding.BindPreferenceString("groupsData", app.Preferences())

	// No need for manual persistence setup - Fyne handles it automatically with BindPreference*

	return schema
}

// Groups data binding accessors
func (s *SettingsSchema) GroupsDataBinding() binding.String {
	return s.groupsData
}

func (s *SettingsSchema) GetGroupsData() string {
	val, _ := s.groupsData.Get()
	return val
}

func (s *SettingsSchema) SetGroupsData(data string) {
	s.groupsData.Set(data)
}

// Binding accessors
func (s *SettingsSchema) GlobalSyncBinding() binding.Bool {
	return s.globalSync
}

func (s *SettingsSchema) ActiveGroupBinding() binding.String {
	return s.activeGroup
}

// Convenience getters
func (s *SettingsSchema) GetGlobalSync() bool {
	val, _ := s.globalSync.Get()
	return val
}

func (s *SettingsSchema) GetActiveGroup() string {
	val, _ := s.activeGroup.Get()
	return val
}

// Convenience setters
func (s *SettingsSchema) SetGlobalSync(enabled bool) {
	s.globalSync.Set(enabled)
}

func (s *SettingsSchema) SetActiveGroup(groupName string) {
	s.activeGroup.Set(groupName)
}

// CreateSettingsUI creates a settings UI using the schema bindings
func (s *SettingsSchema) CreateSettingsUI() fyne.CanvasObject {
	// Global sync checkbox with data binding
	syncCheck := widget.NewCheckWithData("Sync light controls", s.globalSync)

	syncDesc := widget.NewLabel("All light controls move in sync.")
	syncDesc.Wrapping = fyne.TextWrapWord

	return widget.NewCard("Sync Settings", "",
		container.NewVBox(
			syncCheck,
			syncDesc,
		),
	)
}

// Example of how to extend the schema for additional settings
func (s *SettingsSchema) AddCustomSetting(key string, defaultValue any) {
	s.metadata[key] = defaultValue
}

func (s *SettingsSchema) GetCustomSetting(key string) any {
	return s.metadata[key]
}

// Future: Add more typed bindings as needed
// func (s *SettingsSchema) AddIntSetting(key string, defaultValue int) binding.Int
// func (s *SettingsSchema) AddFloatSetting(key string, defaultValue float64) binding.Float
// func (s *SettingsSchema) AddStringSetting(key string, defaultValue string) binding.String
