package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/index.html frontend/style.css frontend/viewer.js
var assets embed.FS

//go:embed example.md
var example []byte

type App struct {
	mu      sync.Mutex
	path    string
	source  string
	editing atomic.Bool
}

func main() {
	viewer := &App{}
	if len(os.Args) == 2 && isMarkdown(os.Args[1]) {
		viewer.path = os.Args[1]
	}
	app := application.New(application.Options{
		Name:     "OpenSplit Route",
		Services: []application.Service{application.NewService(viewer)},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "OpenSplit Route",
		URL:              "/",
		Width:            640,
		Height:           800,
		MinWidth:         340,
		MinHeight:        320,
		BackgroundColour: application.NewRGB(16, 21, 29),
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if viewer.editing.Load() {
			e.Cancel()
			window.EmitEvent("close-editor")
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func routesDirectory() string {
	if base, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(base, "OpenSplit", "Routes")
		if err := os.MkdirAll(dir, 0755); err == nil {
			return dir
		}
	}
	return ""
}

func (a *App) Open() (*Document, error) {
	dialog := application.Get().Dialog.OpenFile().
		SetTitle("Open route").
		AddFilter("Markdown", "*.md;*.markdown;*.mdown")
	if dir := routesDirectory(); dir != "" {
		dialog.SetDirectory(dir)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	doc, err := load(path)
	if err == nil {
		a.path = path
		a.source = doc.Source
	}
	return doc, err
}

func (a *App) Reload() (*Document, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.path == "" {
		a.source = string(example)
		return renderFile("", example)
	}
	doc, err := load(a.path)
	if err == nil {
		a.source = doc.Source
	}
	return doc, err
}
