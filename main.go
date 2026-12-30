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
)

//go:embed ui
var ui embed.FS

func main() {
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
