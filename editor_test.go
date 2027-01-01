package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorPreview(t *testing.T) {
	app := new(App)
	html, err := app.Preview(`## Lift {#up}

**Jump** ~~skip~~ <u onclick="alert()">now</u> <kbd>A</kbd> <mark>split</mark>

| Leg | Time |
| --- | ---: |
| Lift | 1:20 |

PB
: Personal best

Note[^1]

[^1]: Wait.

<script>alert(1)</script>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`<h2 id="up">`, "<strong>Jump</strong>", "<del>skip</del>", "<u>now</u>", "<kbd>A</kbd>", "<mark>split</mark>", `<td align="right">`, "<dl>", "<dt>PB</dt>", `href="#fn:1"`, `id="fn:1"`, `href="#fnref:1"`, `id="fnref:1"`} {
		if !strings.Contains(html, part) {
			t.Errorf("missing %s in %s", part, html)
		}
	}
	if strings.Contains(html, "alert") || strings.Contains(html, "onclick") {
		t.Fatal(html)
	}
}

func TestSyntaxGuide(t *testing.T) {
	entries, err := new(App).Reference()
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string]bool{}
	for _, entry := range entries {
		if entry.Name == "" || entry.Syntax == "" || strings.TrimSpace(entry.HTML) == "" {
			t.Errorf("incomplete example: %+v", entry)
		}
		groups[entry.Group] = true
	}
	for _, group := range []string{"Basic", "Extended", "HTML"} {
		if !groups[group] {
			t.Errorf("missing %s", group)
		}
	}
}

func TestEditRoute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.md")
	original := "\ufeff# Old\r\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	app := &App{path: path}
	doc, err := app.Reload()
	if err != nil || doc.Source != original {
		t.Fatal(doc, err)
	}
	if _, err := app.Preview("# Preview"); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"\x00", strings.Repeat("a", maxRouteSize+1)} {
		if _, err := app.Save(invalid, false); err == nil {
			t.Error("saved invalid route")
		}
	}
	doc, err = app.Save("# New\n", false)
	if err != nil || doc.Source != "\ufeff# New\r\n" {
		t.Fatal(doc, err)
	}
	checkFile(t, path, doc.Source)
	if err := os.WriteFile(path, []byte("Changed elsewhere"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = app.Save("Draft", false); err == nil {
		t.Fatal("overwrote externally changed file")
	}
	checkFile(t, path, "Changed elsewhere")
	if _, err = app.saveFile(path+".txt", "Draft"); err == nil {
		t.Fatal("accepted non-Markdown path")
	}
	copyPath := filepath.Join(filepath.Dir(path), "copy.md")
	if _, err = app.saveFile(copyPath, "Draft"); err != nil {
		t.Fatal(err)
	}
	doc, err = app.Reload()
	if err != nil || doc.Name != "copy.md" || doc.Source != "\ufeffDraft" {
		t.Fatal(doc, err)
	}
	checkFile(t, path, "Changed elsewhere")
}

func checkFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("read %s: %q, %v", path, data, err)
	}
}
