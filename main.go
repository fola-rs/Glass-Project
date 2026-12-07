// main.go is where the program starts. It opens the Glass window and tells
// Wails which Go methods the page is allowed to call. You rarely need to
// change it: your work goes in app.go and internal/.
package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// The line below is a special instruction, not a normal comment: it tells
// Go to pack the built web page (frontend/dist) into glass.exe, so the app
// is one file. `assets` is that packed folder.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Make the App from app.go: the object whose methods the page can call.
	app := NewApp()

	// Open the window and run until it's closed. wails.Run only returns
	// when the app quits.
	err := wails.Run(&options.App{
		Title:  "glass",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets, // serve the packed web page inside the window
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1}, // dark blue, shown before the page loads
		OnStartup:        app.startup,                              // Wails calls this once the window is ready
		// Bind lists the objects whose exported methods become JavaScript
		// functions in frontend/wailsjs/go/main/App.js.
		Bind: []interface{}{
			app,
		},
	})

	// Only reached if the window couldn't open at all.
	if err != nil {
		println("Error:", err.Error())
	}
}
