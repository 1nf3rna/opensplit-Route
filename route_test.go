package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExample(t *testing.T) {
	doc, err := new(App).Reload()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`<h1 id="summit-relay">Summit Relay</h1>`, "<strong>", "<table>", "<details>", "<summary>", `type="checkbox"`} {
		if !strings.Contains(doc.HTML, part) {
			t.Errorf("missing %s", part)
		}
	}
}

func TestRouteNotes(t *testing.T) {
	src := `<details open>
    <summary><h1>Modes</h1></summary>

<details>
    <summary><h2>Notes</h2></summary>

### Walk in checks

- [x] First item
- [Head back](#walk-in-checks)

</details>

</details>`
	doc, err := render("notes", []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"<details open", "<summary><h2>Notes</h2></summary>", `href="#walk-in-checks"`, "checked", `id="walk-in-checks"`} {
		if !strings.Contains(doc.HTML, part) {
			t.Errorf("missing %s in %s", part, doc.HTML)
		}
	}
}

func TestUntrustedHTML(t *testing.T) {
	src := `<script>alert(1)</script>
<iframe src="https://example.org"></iframe>
<img src="https://example.org" onerror="alert(1)">
<a href="javascript:alert(1)">link</a>
<details onclick="alert(1)" style="display:none"><summary>Safe</summary></details>`
	doc, err := render("test", []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"script", "alert", "iframe", "example.org", "onclick", "onerror", "style="} {
		if strings.Contains(doc.HTML, part) {
			t.Errorf("unexpected %s in %s", part, doc.HTML)
		}
	}
}

func TestLocalImages(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "route")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(base, "other.png"), filepath.Join(dir, "my map.png")} {
		if err := os.WriteFile(path, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(path, []byte("![Map](my%20map.png) ![Outside](../other.png) ![Text](notes.md)"), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(doc.HTML, "<img") != 1 || !strings.Contains(doc.HTML, `alt="Map" src="data:image/png;base64,`) || !strings.Contains(doc.HTML, "Outside Text") {
		t.Fatal(doc.HTML)
	}
}

func TestReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Route.MD")
	app := &App{path: path}
	if _, err := app.Reload(); err == nil {
		t.Fatal("expected error on missing file")
	}
	for _, title := range []string{"One", "Two"} {
		if err := os.WriteFile(path, []byte("\ufeff# "+title), 0600); err != nil {
			t.Fatal(err)
		}
		doc, err := app.Reload()
		if err != nil {
			t.Fatal(err)
		}
		if doc.Name != "Route.MD" || !strings.Contains(doc.HTML, title+"</h1>") {
			t.Fatal(doc)
		}
	}
	for _, bad := range [][]byte{{0}, {0xff}, make([]byte, 4<<20+1)} {
		if err := os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := app.Reload(); err == nil {
			t.Error("expected invalid file error")
		}
	}
}
