package main

import (
	"context"
	"embed"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io/fs"
	"os"
)

//go:embed ui
var ui embed.FS

const appVersion = "1.6.0"

func main() {
	// Started by the person's agent: serve the chosen folder, open no window.
	if len(os.Args) > 2 && os.Args[1] == "--mcp" {
		lang := "es"
		if len(os.Args) > 3 && os.Args[3] == "en" {
			lang = "en"
		}
		if err := serveMCP(os.Args[2], lang, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	assets, _ := fs.Sub(ui, "ui")
	a := &App{}
	err := wails.Run(&options.App{
		Title: "ArrozTex", Width: 1230, Height: 810, MinWidth: 840, MinHeight: 610,
		BackgroundColour: options.NewRGB(17, 23, 34),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup: func(ctx context.Context) {
			a.ctx = ctx
			a.notify = func(p Progress) { runtime.EventsEmit(ctx, "progress", p) }
		},
		OnShutdown: func(ctx context.Context) { a.stopAll(); a.store.close() },
		Bind:       []interface{}{a},
	})
	if err != nil {
		fmt.Println(err)
	}
}
