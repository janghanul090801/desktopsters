package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	const (
		preferredWidth  = 1500
		preferredHeight = 940
		minWidth        = 1100
		minHeight       = 720
	)
	width, height, windowMinWidth, windowMinHeight := initialWindowSize(
		preferredWidth, preferredHeight, minWidth, minHeight,
	)

	err := wails.Run(&options.App{
		Title:            "Topster Wallpaper",
		Width:            width,
		Height:           height,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 42, G: 42, B: 42, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
