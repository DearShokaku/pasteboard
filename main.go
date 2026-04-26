package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down...")
		app.Shutdown()
		cancel()
		os.Exit(0)
	}()

	err := wails.Run(&options.App{
		Title:  "Pasteboard",
		Width:  400,
		Height: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 30, A: 255},
		OnStartup: func(appCtx context.Context) {
			app.startup(appCtx)
		},
		OnShutdown: func(appCtx context.Context) {
			app.Shutdown()
		},
		Bind: []interface{}{
			app,
		},
		WindowStartState: options.Normal,
		Frameless:        true,
		AlwaysOnTop:      true,
	})

	if err != nil {
		log.Fatal("Error:", err)
	}
}
