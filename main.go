package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--apply-update" {
		runUpdateHelper(os.Args[2:])
		return
	}
	app := &App{}
	err := wails.Run(&options.App{
		Title:     "Skill Mirror",
		OnStartup: app.startup,
		Bind:      []interface{}{app},
		Width:     1440, Height: 940, MinWidth: 1100, MinHeight: 720,
		BackgroundColour: &options.RGBA{R: 247, G: 247, B: 244, A: 1},
		AssetServer:      &assetserver.Options{Assets: assets},
		Mac:              &mac.Options{TitleBar: mac.TitleBarHiddenInset()},
	})
	if err != nil {
		log.Fatal(err)
	}
}
