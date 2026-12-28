package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed frontend/index.html frontend/style.css frontend/viewer.js
var assets embed.FS

//go:embed example.md
var example []byte

type App struct {
	mu   sync.Mutex
	path string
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
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "OpenSplit Route",
		URL:              "/",
		Width:            640,
		Height:           800,
		MinWidth:         340,
		MinHeight:        320,
		BackgroundColour: application.NewRGB(16, 21, 29),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) Open() (*Document, error) {
	dialog := application.Get().Dialog.OpenFile().
		SetTitle("Open route").
		AddFilter("Markdown", "*.md;*.markdown;*.mdown")
	if base, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(base, "OpenSplit", "Routes")
		if err := os.MkdirAll(dir, 0755); err == nil {
			dialog.SetDirectory(dir)
		}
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
