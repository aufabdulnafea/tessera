package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every doc page renders, every example is used on some page, and whole-page examples serve for their iframes.
func TestDocs(t *testing.T) {
	site := newSite()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	used := "" // all pages' HTML
	for _, s := range sections {
		for _, d := range s.Docs {
			w := get("/docs/" + d.Slug)
			if w.Code != http.StatusOK || !strings.HasSuffix(strings.TrimSpace(w.Body.String()), "</html>") { // a render error cuts the page short
				t.Fatalf("%s: %d", d.Slug, w.Code)
			}
			used += w.Body.String()
		}
	}
	src, _ := files.ReadFile("pages.html")
	names, _ := files.ReadDir("examples")
	for _, f := range names {
		name := strings.TrimSuffix(f.Name(), ".html")
		if !strings.Contains(string(src), `{{template "example" "`+name+`"}}`) {
			t.Errorf("example %s is on no page", name)
		}
	}

	for _, p := range []string{"/preview/auth-page", "/preview/topbar-page", "/docs-static/docs.css", "/docs-static/docs.js", "/demo/modal", "/demo/clock"} {
		if w := get(p); w.Code != http.StatusOK {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	if get("/docs/nope").Code != http.StatusNotFound {
		t.Fatal("unknown page should 404")
	}
}

func TestHighlight(t *testing.T) {
	got := string(highlight(`<a href="/x" x-on:click="go()">{{icon "edit"}} · & </a>`))
	for _, want := range []string{`<span class="tk-tag">&lt;a</span>`, `<span class="tk-attr">href</span>`, `<span class="tk-str">&#34;/x&#34;</span>`, `<span class="tk-tmpl">{{icon &#34;edit&#34;}}</span>`, ` · &amp; `} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// The static export writes every page under the base path, with assets alongside.
func TestExport(t *testing.T) {
	dir := t.TempDir()
	if err := export(dir, "/base"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "docs", "button", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="/base/ui/ui.css`, `href="/base/docs/introduction"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, f := range []string{"index.html", "ui/alpine.min.js", "docs-static/docs.css", "preview/auth-page/index.html", "demo/modal/index.html"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}
