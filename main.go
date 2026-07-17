package main

import (
	"embed"
	"os"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	launchMode := parseLaunchMode(os.Args[1:])
	app := NewAppWithLaunchMode(launchMode)

	appOptions := &options.App{
		Title:  "EQL - Log Parser",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	}
	if launchMode.Overlay {
		appOptions.Title = "EQL DPS Overlay"
		appOptions.Width = 320
		appOptions.Height = 280
		appOptions.MinWidth = 240
		appOptions.MinHeight = 130
		appOptions.MaxWidth = 620
		appOptions.MaxHeight = 800
		appOptions.Frameless = true
		appOptions.AlwaysOnTop = true
		appOptions.BackgroundColour = &options.RGBA{R: 8, G: 13, B: 12, A: 1}
	}

	err := wails.Run(appOptions)

	if err != nil {
		println("Error:", err.Error())
	}
}

func parseLaunchMode(args []string) LaunchMode {
	mode := LaunchMode{}
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--dps-overlay":
			mode.Overlay = true
		case "--log-path":
			if index+1 < len(args) {
				index++
				mode.LogPath = strings.TrimSpace(args[index])
			}
		case "--after-raw-line-id":
			if index+1 < len(args) {
				index++
				if value, err := strconv.ParseInt(args[index], 10, 64); err == nil && value > 0 {
					mode.AfterRawLineID = value
				}
			}
		case "--overlay-control-file":
			if index+1 < len(args) {
				index++
				mode.ControlFile = strings.TrimSpace(args[index])
			}
		case "--live-session":
			mode.LiveSession = true
		}
	}
	return mode
}
