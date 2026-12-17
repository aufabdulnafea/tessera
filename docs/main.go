// Command docs serves the tessera documentation site, built with tessera itself.
//
//	go run ./docs   # then open http://localhost:8080 (ADDR=:9000 to change)
//	OUT=_site BASE=/tessera go run ./docs   # write it as static files, for GitHub Pages
//
// Each component page is a "doc/<slug>" template in pages.html. Its examples are files in examples/:
// one file is both the live preview and the code shown under it, so the two never drift apart.
// An example that calls {{template "head" is a whole page and previews in an iframe.
package main

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/aufabdulnafea/tessera"
)

//go:embed layout.html pages.html examples static
var files embed.FS

type doc struct{ Slug, Title, Desc string }

type section struct {
	Title string
	Docs  []doc
}

var sections = []section{
	{"Getting started", []doc{
		{"introduction", "Introduction", "A component library for Go, htmx and Alpine apps. No build step, no node_modules: one Go module."},
		{"installation", "Installation", "Add the module, mount its files and render your first page."},
		{"theming", "Theming", "Light and dark from one set of CSS variables. Change the accent, or every colour."},
		{"themes", "Theme builder", "Make your own palette: base and accent colours, radius, font and shadow, with contrast checks, previewed live and copied as CSS."},
		{"templates", "Templates", "The page shell and the slots your app fills in."},
		{"htmx", "htmx patterns", "Modals, toasts, polling and redirects, and the Go helpers that drive them."},
		{"go", "Go API", "Everything the Go package exports."},
		{"typography", "Typography", "Long-form text, keyboard keys, code and dividers."},
		{"icons", "Icons", "Stroke icons drawn in currentColor, rendered with {{icon \"name\"}}."},
		{"ai", "AI agents", "A skill that teaches Claude Code, Cursor, Codex and other coding agents to build with the kit."},
	}},
	{"Components", []doc{
		{"accordion", "Accordion", "Stacked sections that open one at a time, with no JavaScript."},
		{"alert", "Alert", "A callout for information, success, warnings and errors."},
		{"auth", "Auth page", "A centred sign-in page with the brand on top."},
		{"avatar", "Avatar", "Initials on a colour picked from the name."},
		{"badge", "Chip, pill & badge", "Small labels: neutral or coloured chips, status pills with a dot, and badges."},
		{"breadcrumbs", "Breadcrumbs", "Where the page sits in the hierarchy."},
		{"button", "Button", "Displays a button or a link that looks like one."},
		{"card", "Card", "A surface for grouped content, plus the section-card and empty-state layouts."},
		{"confirm", "Confirm", "A two-step button for destructive actions."},
		{"copy", "Copy field", "Read-only text with a copy button that works even on plain-http pages."},
		{"dialog", "Dialog", "A modal window that turns into a draggable bottom sheet on phones."},
		{"disclosure", "Disclosure", "A quiet show-more toggle."},
		{"dropdown", "Dropdown menu", "A menu of actions behind a button, with keyboard support."},
		{"form", "Form fields", "Labels, inputs, selects, textareas, checkboxes, hints and messages."},
		{"layout", "Layout", "Page width, headers, stacks, rows and columns that collapse on phones."},
		{"lists", "Lists", "Bordered rows, divided lines and activity logs."},
		{"pagination", "Pagination", "Page links with gaps, worked out by the server."},
		{"password", "Password", "A password input with a show/hide toggle."},
		{"progress", "Progress & skeleton", "Progress bars, and placeholders while content loads."},
		{"scroll", "Scroll area", "A box that scrolls on its own, with thin scrollbars and edges that fade."},
		{"segmented", "Segmented control", "Radio buttons drawn as one switch."},
		{"settings", "Settings section", "Title on the left, controls on the right; stacks on phones."},
		{"sidenav", "Side menu", "A vertical menu beside the content; a sideways strip on phones."},
		{"spinner", "Spinner", "Loading states for buttons, and copy that swaps while a request runs."},
		{"stats", "Stat", "Key numbers with a label and how they changed."},
		{"steps", "Steps", "A numbered list of instructions joined by a line."},
		{"switch", "Switch", "An on/off toggle that is a real checkbox."},
		{"table", "Table", "A data table that scrolls sideways inside its card."},
		{"tabs", "Tabs", "Switch between panels on one page, or between pages."},
		{"theme", "Theme menu", "Light, dark or system, remembered per browser and applied before first paint."},
		{"tile", "Tile", "A status card for grids of things: header, facts, tags and actions."},
		{"toast", "Toast", "Brief messages from the server, sent as an htmx response header."},
		{"tooltip", "Tooltip", "A short label on hover and keyboard focus, in CSS only."},
		{"topbar", "Top bar", "The app header. On phones its links become a bottom tab bar you can swipe between."},
	}},
}

type example struct {
	Name string
	Raw  string
	Page bool          // a whole page: previewed in an iframe
	HTML template.HTML // the rendered preview, for the others
}

type page struct {
	Title    string
	Doc      doc
	Sections []section
	Prev     *doc
	Next     *doc
	Icons    []string
	Section  string
}

// exData is what an example renders with: .Title for whole pages, .Error/.Flash for "msgs".
type exData struct{ Title, Error, Flash string }

func main() {
	if out := os.Getenv("OUT"); out != "" {
		if err := export(out, os.Getenv("BASE")); err != nil {
			log.Fatal(err)
		}
		return
	}
	addr := cmp.Or(os.Getenv("ADDR"), ":8080")
	log.Println("docs on", addr)
	log.Fatal(http.ListenAndServe(addr, newSite()))
}

func newSite() http.Handler {
	var t *template.Template
	examples := map[string]*example{}
	ex := func(name string) (*example, error) {
		e, ok := examples[name]
		if !ok {
			return nil, fmt.Errorf("no example %q", name)
		}
		c := *e // a copy: requests render concurrently
		if !c.Page {
			var b bytes.Buffer
			if err := t.ExecuteTemplate(&b, "ex/"+name, exData{Title: "Preview"}); err != nil {
				return nil, err
			}
			c.HTML = template.HTML(b.String())
		}
		return &c, nil
	}
	// render runs a template whose name is computed, which {{template}} can't do
	render := func(name string, data any) (template.HTML, error) {
		var b bytes.Buffer
		err := t.ExecuteTemplate(&b, name, data)
		return template.HTML(b.String()), err
	}
	t = tessera.Templates(template.FuncMap{"ex": ex, "hl": highlight, "render": render})
	template.Must(t.ParseFS(files, "layout.html", "pages.html"))
	names, _ := fs.Glob(files, "examples/*.html")
	for _, f := range names {
		b, _ := files.ReadFile(f)
		name := strings.TrimSuffix(strings.TrimPrefix(f, "examples/"), ".html")
		raw := strings.TrimSpace(string(b))
		examples[name] = &example{Name: name, Raw: raw, Page: strings.Contains(raw, `{{template "head"`)}
		template.Must(t.New("ex/" + name).Parse(raw))
	}

	var all []doc
	for _, s := range sections {
		all = append(all, s.Docs...)
	}
	icons := make([]string, 0, len(tessera.Icons))
	for k := range tessera.Icons {
		icons = append(icons, k)
	}
	sort.Strings(icons)

	mux := http.NewServeMux()
	mux.Handle("GET /ui/", tessera.Static())
	static, _ := fs.Sub(files, "static")
	mux.Handle("GET /docs-static/", http.StripPrefix("/docs-static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/introduction", http.StatusFound)
	})
	mux.HandleFunc("GET /docs/{slug}", func(w http.ResponseWriter, r *http.Request) {
		i := slices.IndexFunc(all, func(d doc) bool { return d.Slug == r.PathValue("slug") })
		if i < 0 {
			http.NotFound(w, r)
			return
		}
		p := page{Title: all[i].Title, Doc: all[i], Sections: sections, Icons: icons}
		for _, s := range sections {
			if slices.Contains(s.Docs, all[i]) {
				p.Section = s.Title
			}
		}
		if i > 0 {
			p.Prev = &all[i-1]
		}
		if i+1 < len(all) {
			p.Next = &all[i+1]
		}
		tessera.Render(w, t, http.StatusOK, "docpage", p)
	})
	// whole-page examples, for the iframes
	mux.HandleFunc("GET /preview/{name}", func(w http.ResponseWriter, r *http.Request) {
		e, ok := examples[r.PathValue("name")]
		if !ok || !e.Page {
			http.NotFound(w, r)
			return
		}
		tessera.Render(w, t, http.StatusOK, "ex/"+e.Name, exData{Title: "Preview"})
	})

	// endpoints the live examples call
	mux.HandleFunc("POST /demo/toast", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("ok") != "" {
			tessera.Toast(w, "Saved.", true)
			return
		}
		tessera.Toast(w, "Something went wrong.", false)
	})
	mux.HandleFunc("POST /demo/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		tessera.Toast(w, "Done after 1.5 s.", true)
	})
	mux.HandleFunc("GET /demo/modal", func(w http.ResponseWriter, r *http.Request) {
		tessera.Render(w, t, http.StatusOK, "demo-modal", exData{})
	})
	mux.HandleFunc("POST /demo/modal", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("name") == "" {
			tessera.Render(w, t, http.StatusOK, "demo-modal", exData{Error: "Give it a name."})
			return
		}
		tessera.Toast(w, "Added "+r.FormValue("name")+".", true, "saved")
	})
	mux.HandleFunc("GET /demo/clock", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().Format("15:04:05")
		if tessera.Unchanged(w, r, now[:7]) { // changes every 10 seconds
			return
		}
		fmt.Fprintf(w, `<span class="pill ok live"><i></i>Updated %s</span>`, now)
	})
	mux.HandleFunc("POST /demo/login", func(w http.ResponseWriter, r *http.Request) {
		tessera.Redirect(w, r, "/preview/auth-page")
	})

	// the docs frame their own whole-page examples
	tessera.CSP = strings.Replace(tessera.CSP, "frame-ancestors 'none'", "frame-ancestors 'self'; frame-src 'self'", 1)
	return tessera.Secure(mux)
}

// export writes the site under dir as static files, served at the URL prefix base (e.g. /tessera on GitHub Pages).
// shortcut: a static host can't answer the POST demos (toast, slow, login) and the clock is frozen at build time;
// host the Go server if those must work.
func export(dir, base string) error {
	site := newSite()
	paths := []string{"/demo/modal", "/demo/clock"}
	for _, s := range sections {
		for _, d := range s.Docs {
			paths = append(paths, "/docs/"+d.Slug)
		}
	}
	names, _ := fs.Glob(files, "examples/*.html")
	for _, f := range names {
		if b, _ := files.ReadFile(f); bytes.Contains(b, []byte(`{{template "head"`)) {
			paths = append(paths, "/preview/"+strings.TrimSuffix(filepath.Base(f), ".html"))
		}
	}
	assets := []string{"/ui/ui.css", "/ui/ui.js", "/ui/htmx.min.js", "/ui/alpine.min.js"}
	statics, _ := fs.Glob(files, "static/*")
	for _, f := range statics {
		assets = append(assets, "/docs-static/"+strings.TrimPrefix(f, "static/"))
	}

	write := func(path string, b []byte) error {
		path = filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, b, 0o644)
	}
	get := func(path string) ([]byte, error) {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK {
			return nil, fmt.Errorf("%s: %d", path, w.Code)
		}
		return w.Body.Bytes(), nil
	}
	for _, p := range assets {
		b, err := get(p)
		if err == nil {
			err = write(p, b)
		}
		if err != nil {
			return err
		}
	}
	// every root-relative URL in the pages is an attribute value; code samples are escaped (&#34;) so they stay as written
	prefix := strings.NewReplacer(`="/`, `="`+base+"/")
	for _, p := range paths {
		b, err := get(p)
		if err == nil {
			err = write(p+"/index.html", []byte(prefix.Replace(string(b))))
		}
		if err != nil {
			return err
		}
	}
	// the server redirects / to the first page
	return write("index.html", []byte(`<!DOCTYPE html><meta http-equiv="refresh" content="0; url=`+base+`/docs/introduction/">`))
}
