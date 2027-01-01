package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	renderer "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
)

const maxRouteSize = 4 << 20

type Document struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	HTML   string `json:"html"`
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown":
		return true
	}
	return false
}

func readLimited(f *os.File, limit int64) ([]byte, error) {
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("file exceeds size limit")
	}
	return data, err
}

func readRoute(path string) ([]byte, error) {
	if !isMarkdown(path) {
		return nil, errors.New("choose a Markdown file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	src, err := readLimited(f, maxRouteSize)
	if err != nil {
		return nil, fmt.Errorf("reading route (4 MiB maximum): %w", err)
	}
	return src, nil
}

func load(path string) (*Document, error) {
	src, err := readRoute(path)
	if err != nil {
		return nil, err
	}
	return renderFile(path, src)
}

func renderFile(path string, src []byte) (*Document, error) {
	if path == "" {
		return render("Example route", src, nil)
	}
	root, _ := os.OpenRoot(filepath.Dir(path))
	if root != nil {
		defer root.Close()
	}
	return render(filepath.Base(path), src, root)
}

// Preserve collapsible route notes, but keep scripts, styles, event handlers
// and arbitrary navigation out of the desktop webview.
func routePolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("h1", "h2", "h3", "h4", "h5", "h6", "p", "br", "hr", "ul", "ol", "li",
		"dl", "dt", "dd", "u", "ins", "small", "abbr",
		"strong", "em", "b", "i", "del", "s", "mark", "sub", "sup", "kbd", "pre", "code", "blockquote",
		"table", "thead", "tbody", "tfoot", "tr", "th", "td", "details", "summary", "a", "img", "input")
	p.AllowAttrs("id").Matching(regexp.MustCompile("^[a-zA-Z0-9_-]+$")).OnElements("h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowAttrs("id").Matching(regexp.MustCompile("^fn(ref[0-9]*)?:[0-9]+$")).OnElements("li", "sup")
	p.AllowAttrs("align").Matching(regexp.MustCompile("^(left|center|right)$")).OnElements("th", "td")
	p.AllowAttrs("title").OnElements("abbr")
	p.AllowAttrs("href").Matching(regexp.MustCompile("^#[a-zA-Z0-9_:-]+$")).OnElements("a")
	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	p.AllowAttrs("open").OnElements("details")
	p.AllowAttrs("type").Matching(regexp.MustCompile("^checkbox$")).OnElements("input")
	p.AllowAttrs("disabled", "checked").OnElements("input")
	p.AllowAttrs("src", "alt", "title").OnElements("img")
	return p
}

var policy = routePolicy()
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.TaskList, extension.Strikethrough, extension.Linkify,
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
		extension.Footnote, extension.DefinitionList),
	goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithAttribute()),
	// Raw HTML is sanitized immediately after conversion.
	goldmark.WithRendererOptions(renderer.WithUnsafe()),
)

func render(name string, src []byte, root *os.Root) (*Document, error) {
	if len(src) > maxRouteSize {
		return nil, errors.New("route exceeds 4 MiB maximum")
	}
	original := string(src)
	src = bytes.TrimPrefix(src, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(src) || bytes.IndexByte(src, 0) >= 0 {
		return nil, errors.New("expected UTF-8 Markdown")
	}
	var buf bytes.Buffer
	if err := markdown.Convert(src, &buf); err != nil {
		return nil, err
	}
	safe := policy.SanitizeBytes(buf.Bytes())
	return &Document{Name: name, Source: original, HTML: inlineImages(safe, root)}, nil
}

// Keep the route directory off the asset server. Only embed local raster
// images beneath it, with a shared budget for the entire document.
func inlineImages(safe []byte, root *os.Root) string {
	z := html.NewTokenizer(bytes.NewReader(safe))
	var out strings.Builder
	remaining := int64(16 << 20)
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			return out.String()
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			out.Write(z.Raw())
			continue
		}
		tag, more := z.TagName()
		if string(tag) != "img" {
			out.Write(z.Raw())
			continue
		}
		var src, alt string
		for more {
			var key, val []byte
			key, val, more = z.TagAttr()
			switch string(key) {
			case "src":
				src = string(val)
			case "alt":
				alt = string(val)
			}
		}
		if data, mime := localImage(root, src, remaining); data != nil {
			remaining -= int64(len(data))
			fmt.Fprintf(&out, `<img alt="%s" src="data:%s;base64,%s">`, html.EscapeString(alt), mime, base64.StdEncoding.EncodeToString(data))
		} else {
			out.WriteString(html.EscapeString(alt))
		}
	}
}

func localImage(root *os.Root, src string, remaining int64) ([]byte, string) {
	u, err := url.Parse(src)
	if root == nil || remaining <= 0 || err != nil || u.IsAbs() || u.Host != "" || !filepath.IsLocal(u.Path) {
		return nil, ""
	}
	info, err := root.Stat(u.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > remaining {
		return nil, ""
	}
	f, err := root.Open(u.Path)
	if err != nil {
		return nil, ""
	}
	data, err := readLimited(f, remaining)
	if err != nil {
		return nil, ""
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return data, mime
	}
	return nil, ""
}
