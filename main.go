package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
)

func main() {
	a := app.NewWithID("com.tackettfam.xynlighting")
	w := a.NewWindow("XynLighting")
	w.Resize(fyne.NewSize(500, 600))

	// Set app and window icon
	if iconResource := loadAppIcon(); iconResource != nil {
		a.SetIcon(iconResource)
		w.SetIcon(iconResource)
	}

	app := NewApp(a, w)
	app.ShowHome()

	// Setup system tray
	if desk, ok := a.(desktop.App); ok {
		menu := fyne.NewMenu("XynLighting",
			fyne.NewMenuItem("Show", func() {
				w.Show()
			}),
			fyne.NewMenuItem("Hide", func() {
				w.Hide()
			}),
		)
		desk.SetSystemTrayMenu(menu)
	}

	w.SetCloseIntercept(func() {
		w.Hide()
	})

	// Save settings immediately when app lifecycle ends
	a.Lifecycle().SetOnStopped(func() {
		app.keylights.DoSave()
		closeLogging()
	})

	w.ShowAndRun()
}

type App struct {
	fyneApp    fyne.App
	window     fyne.Window
	keylights  *KeylightManager
	settings   *Settings
	currentTab *container.AppTabs
}

func NewApp(a fyne.App, w fyne.Window) *App {
	app := &App{
		fyneApp:   a,
		window:    w,
		keylights: NewKeylightManager(a),
		settings:  LoadSettings(a),
	}

	// Register callback to clean up groups when lights are removed
	app.keylights.AddRemoveCallback(func(serialNumber string) {
		app.settings.RemoveLightFromAllGroups(serialNumber)
	})

	return app
}

func (a *App) ShowHome() {
	homeView := a.createHomeView()
	settingsView := a.createSettingsView()

	tabs := container.NewAppTabs(
		container.NewTabItem("Lights", homeView),
		container.NewTabItem("Settings", settingsView),
	)

	// Start on Settings tab if no lights are configured to encourage scanning
	lights := a.keylights.GetKeylights()
	if len(lights) == 0 {
		tabs.SelectTab(tabs.Items[1]) // Switch to Settings tab
	}

	a.currentTab = tabs
	a.window.SetContent(tabs)
}
