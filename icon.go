package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

//go:embed assets/web/icon-512.png
var iconData []byte

// loadAppIcon loads the application icon
func loadAppIcon() fyne.Resource {
	if len(iconData) > 0 {
		return &fyne.StaticResource{
			StaticName:    "icon.png",
			StaticContent: iconData,
		}
	}

	// Fallback: try to load from file system
	iconPaths := []string{
		"assets/web/icon-512.png",
		"assets/web/icon-192.png",
		"assets/web/apple-touch-icon.png",
	}

	for _, path := range iconPaths {
		if resource, err := fyne.LoadResourceFromPath(path); err == nil {
			return resource
		}
	}

	// Return nil if no icon found - Fyne will use default
	return nil
}

// loadPowerToggleIcon returns a theme-aware power toggle SVG icon
func loadPowerToggleIcon() fyne.Resource {
	// Get the embedded SVG data from the proper power toggle icon
	svgData := resourcePowerToggleSvgData

	// Recolor the SVG to match the current theme's foreground color
	// This makes the icon theme-aware by updating the fill color
	recoloredSVG, err := canvas.RecolorSVG(svgData, theme.ForegroundColor())
	if err != nil {
		// Fallback to original if recoloring fails
		return resourcePowerToggleSvg
	}

	// Create a new resource with the recolored SVG
	return fyne.NewStaticResource("power-toggle-themed.svg", recoloredSVG)
}
