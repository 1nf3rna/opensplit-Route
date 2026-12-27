package main

import (
	"context"
	"embed"
	"log"
	"os"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed frontend/index.html frontend/style.css frontend/viewer.js
var assets embed.FS

//go:embed example.md
var example []byte

type App struct {
	ctx  context.Context
	mu   sync.Mutex
	path string
}

func main() {
	app := &App{}
	if len(os.Args) == 2 && isMarkdown(os.Args[1]) {
		app.path = os.Args[1]
	}
	err := wails.Run(&options.App{
		Title: "OpenSplit Route", Width: 640, Height: 800,
		MinWidth: 340, MinHeight: 320,
		BackgroundColour: options.NewRGB(16, 21, 29),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}

func (a *App) Open() (*Document, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open route",
		Filters: []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md;*.markdown;*.mdown"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	doc, err := load(path)
	if err == nil {
		a.path = path
	}
	return doc, err
}

func (a *App) Reload() (*Document, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.path == "" {
		return render("Example route", example, nil)
	}
	return load(a.path)
}
