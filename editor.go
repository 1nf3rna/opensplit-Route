package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (a *App) SetEditing(editing bool) {
	a.editing.Store(editing)
}

func (a *App) Preview(source string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	doc, err := renderFile(a.path, []byte(source))
	if err != nil {
		return "", err
	}
	return doc.HTML, nil
}

func (a *App) Save(source string, saveAs bool) (*Document, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	path := a.path
	if saveAs || path == "" {
		dir, name := filepath.Split(path)
		if path == "" {
			dir, name = routesDirectory(), "My route.md"
		}
		dialog := application.Get().Dialog.SaveFile().
			SetFilename(name).
			AddFilter("Markdown", "*.md;*.markdown;*.mdown")
		if dir != "" {
			dialog.SetDirectory(dir)
		}
		selected, err := dialog.PromptForSingleSelection()
		if err != nil || selected == "" {
			return nil, err
		}
		path = selected
		if filepath.Ext(path) == "" {
			path += ".md"
			// The dialog did not confirm replacing this file.
			if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
				return nil, errors.New("choose the full filename including .md to replace an existing route")
			}
		}
	}
	doc, err := a.saveFile(path, source)
	if err == nil {
		a.editing.Store(false)
	}
	return doc, err
}

func (a *App) saveFile(path, source string) (*Document, error) {
	if !isMarkdown(path) {
		return nil, errors.New("choose a Markdown filename")
	}
	// Textareas normalise line endings to LF.
	if strings.Contains(a.source, "\r\n") {
		source = strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\n", "\r\n")
	}
	if strings.HasPrefix(a.source, "\ufeff") && !strings.HasPrefix(source, "\ufeff") {
		source = "\ufeff" + source
	}
	data := []byte(source)
	doc, err := renderFile(path, data)
	if err != nil {
		return nil, err
	}
	if path == a.path {
		disk, err := readRoute(path)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(disk, []byte(a.source)) {
			return nil, errors.New("the route changed on disk. Use Save as to keep your edits in a separate file")
		}
	}
	if err := writeRoute(path, data); err != nil {
		return nil, err
	}
	a.path, a.source = path, doc.Source
	return doc, nil
}

// Finish writing a sibling file before replacing the route.
func writeRoute(path string, data []byte) error {
	mode := os.FileMode(0600)
	if info, err := os.Stat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("expected a regular file")
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".route-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
