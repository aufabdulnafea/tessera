---
name: tessera
description: Build server-rendered Go + htmx + Alpine apps with the github.com/aufabdulnafea/tessera component kit. Use when a Go project imports github.com/aufabdulnafea/tessera, when the user wants a new web app, dashboard or admin tool built with tessera, or asks for pages, forms, dialogs, toasts, tiles, menus or other UI in a tessera app.
---

# Tessera

One Go module with the CSS, JS, vendored htmx and Alpine (CSP build), base templates, icons and server helpers. Everything is embedded: no npm, no bundler, no Tailwind, no build step. Pages are Go `html/template`s; htmx swaps fragments; the server answers with HTML, a toast or a redirect.

Full docs with live examples: `go run ./docs` in the tessera repo, then http://localhost:8080. Every component page shows the exact markup. When unsure of a component's markup, read `docs/examples/<name>.html` in the module (`go env GOMODCACHE`/github.com/aufabdulnafea/tessera@*/docs/examples) and copy it.

## Hard rules

1. **Strict CSP.** No inline `<script>`, no `style=""`, no `on*=""` handlers. Alpine is the CSP build: markup may only call methods/read properties of components registered with `Alpine.data(...)` (`x-on:click="toggle()"`, `x-show="open"`), not arbitrary JS expressions. Put app JS in a file loaded by the `headextra` slot.
2. **Don't write CSS for what the kit has.** Use its classes (below). Theme by overriding variables in your own CSS: `:root{--accent:light-dark(#0a7,#5d9)}`, or a named palette `[data-palette=mine]{--accent:...;--r:8px}` set on `<html>` or picked with `data-palette-set="mine"` buttons (built in: blue green rose orange violet); `{{template "palettemenu"}}` in navtools lets people pick. Palettes can set any variable, including `--bg --card --fg --muted --font --mono --shadow --primary`.
3. **Use `{{icon "name"}}` for icons**; an unknown name fails the render. Add icons at startup: `tessera.Icons["name"] = "<path d=…/>"`. Names: `activity alert alertcircle archive arrowdown arrowleft arrowright arrowup arrowupright at ban battery bell bluetooth book bookmark box briefcase building bulb calendar camera card cart chart chat check checkcircle chevdown chevleft chevright chevsleft chevsright chevup chevupdown clipboard clock cloud code columns contrast copy cpu database dots dotsv download drive edit external eye eyeoff file filetext filter flag folder gear globe grid hash headphones heart help history home hourglass image inbox info key keyboard laptop layers link list loader lock login logout mail map maximize menu message mic minimize minus monitor moon mute navigation network palette paperclip pause phone pie pin play plug plus pluscircle power printer qr redo refresh repeat restart router rss save search send server share shield shieldcheck sidebar signal sliders smile sort sparkle star stop sun table tablet tag terminal thermometer thumbdown thumbup timer trash trenddown trendup tv undo unlock upload user userplus users video volume wifi wifioff x xcircle zap zoomin zoomout`.
4. **Server answers htmx requests with** `tessera.Render` (HTML), `tessera.Toast` (204 + toast), `tessera.Redirect`, or `tessera.Unchanged` (204 for polls).
5. Extra origins must be allowed in `tessera.CSP` before serving. Edit a directive that is already there, because browsers ignore a repeated one: `tessera.CSP = strings.Replace(tessera.CSP, "img-src 'self'", "img-src 'self' https://img.example.com", 1)`. Append only new ones: `tessera.CSP += "; font-src 'self'"`.
6. Your own static files need their own cache busting; `assetv` only covers the kit's.

## Build an app

Needs Go 1.26 or newer. This is a complete app: list, add in a modal, validate, delete, test. Start from it and replace the notes with the user's data.

```sh
go mod init myapp && go get github.com/aufabdulnafea/tessera@latest
```

`main.go`

```go
package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aufabdulnafea/tessera"
)

//go:embed pages.html static
var files embed.FS

type note struct {
	ID      int
	Text    string
	Created time.Time
}

type page struct {
	Title, Error, Flash string
	Text                string // what the user typed, kept when the form comes back with an error
	Notes               []note
}

func newApp() http.Handler {
	t := template.Must(tessera.Templates(nil).ParseFS(files, "pages.html"))
	var mu sync.Mutex // in-memory store; swap for your database
	var notes []note
	nextID := 1
	list := func() []note { mu.Lock(); defer mu.Unlock(); return slices.Clone(notes) }

	mux := http.NewServeMux()
	mux.Handle("GET /ui/", tessera.Static())
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		tessera.Render(w, t, 200, "home", page{Title: "Notes", Notes: list()})
	})
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) { // fragment
		tessera.Render(w, t, 200, "notes", page{Notes: list()})
	})
	mux.HandleFunc("GET /notes/new", func(w http.ResponseWriter, r *http.Request) { // into the modal
		tessera.Render(w, t, 200, "noteform", page{})
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		text := strings.TrimSpace(r.FormValue("text"))
		if text == "" || len(text) > 200 {
			tessera.Render(w, t, 422, "noteform", page{Error: "Write 1 to 200 characters.", Text: text})
			return
		}
		mu.Lock()
		notes = append(notes, note{nextID, text, time.Now()})
		nextID++
		mu.Unlock()
		tessera.Toast(w, "Saved.", true, "saved", "refresh") // close the modal, reload the list
	})
	mux.HandleFunc("POST /notes/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		mu.Lock()
		n := len(notes)
		notes = slices.DeleteFunc(notes, func(x note) bool { return x.ID == id })
		found := len(notes) < n
		mu.Unlock()
		if !found {
			tessera.Toast(w, "That note is already gone.", false, "refresh")
			return
		}
		tessera.Toast(w, "Deleted.", true, "refresh")
	})
	return tessera.Secure(mux)
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", newApp()))
}
```

`pages.html`

```html
{{define "appname"}}Notes{{end}}
{{define "navlinks"}}{{template "navlink" (dict "Href" "/" "Icon" "file" "Label" "Notes" "On" (eq .Title "Notes"))}}{{end}}
{{define "headextra"}}<link rel="stylesheet" href="/static/app.css"><script src="/static/app.js" defer></script>{{end}}

{{define "home"}}{{template "head" .}}{{template "topbar" .}}
<main class="wrap">
  <div class="pagehead">
    <div><h1>Notes</h1><p class="muted">Short things to remember.</p></div>
    <div class="row"><button class="btn primary" hx-get="/notes/new" hx-target="#modal-body">{{icon "plus"}}<span class="lbl">Add note</span></button></div>
  </div>
  <section hx-get="/notes" hx-trigger="refresh from:body">{{template "notes" .}}</section>
</main>
{{template "foot" .}}{{end}}

{{define "notes"}}{{if .Notes}}<ul class="card rows">{{range .Notes}}
  <li>
    <div class="grow"><b>{{.Text}}</b><p class="muted">{{ago .Created}}</p></div>
    <span class="confirm" x-data="confirm" x-on:click.outside="close()">
      <button type="button" class="btn ghost danger-text" x-show="!open" x-on:click="toggle()">Delete</button>
      <span class="row" x-show="open" x-cloak>
        <button class="btn danger" hx-post="/notes/{{.ID}}/delete" hx-swap="none">Delete for good</button>
        <button type="button" class="btn ghost" x-on:click="close()">Keep</button>
      </span>
    </span>
  </li>{{end}}
</ul>{{else}}<div class="empty card">{{icon "file" "big"}}<h2>No notes yet</h2><p class="muted">Add the first one.</p></div>{{end}}{{end}}

{{define "noteform"}}<form class="stack" hx-post="/notes" hx-target="#modal-body">
  {{template "modalhead" (dict "Title" "Add note")}}
  {{template "msgs" .}}
  <label x-data="count">Text <textarea name="text" maxlength="200" x-ref="field" x-on:input="update()" autofocus>{{.Text}}</textarea><span class="hint" x-text="label"></span></label>
  <div class="row modalfoot"><span class="grow"></span>
    <button type="button" class="btn ghost" data-close>Cancel</button><button class="btn primary">Save</button></div>
</form>{{end}}
```

`static/app.css`, the theme and whatever the kit lacks

```css
:root { --accent: light-dark(#0a7, #5d9); }
```

`static/app.js`, your Alpine components

```js
document.addEventListener('alpine:init', () => {
  Alpine.data('count', () => ({
    label: '',
    init() { this.update(); },
    update() { this.label = `${this.$refs.field.value.length} / 200`; },
  }));
});
```

`main_test.go`

```go
package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestApp(t *testing.T) {
	app := newApp()
	do := func(method, path string, form url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	home := func() string {
		w := do("GET", "/", nil)
		if w.Code != 200 || !strings.HasSuffix(strings.TrimSpace(w.Body.String()), "</html>") { // a render error cuts the page short
			t.Fatalf("home: %d %s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	home() // empty state
	if w := do("GET", "/notes/new", nil); !strings.HasSuffix(w.Body.String(), "</form>") {
		t.Fatal("form cut short")
	}
	if w := do("POST", "/notes", url.Values{"text": {""}}); w.Code != 422 {
		t.Fatalf("empty note: %d", w.Code)
	}
	if w := do("POST", "/notes", url.Values{"text": {"Buy milk"}}); w.Code != 204 {
		t.Fatalf("add: %d", w.Code)
	}
	if !strings.Contains(home(), "Buy milk") {
		t.Fatal("note missing")
	}
	do("POST", "/notes/1/delete", nil)
	if strings.Contains(home(), "Buy milk") {
		t.Fatal("note not deleted")
	}
}
```

How it fits together:

- A full page is `head` + `topbar` + `<main class="wrap">` + `foot`. A fragment is its own `define`, included in the page and also served alone for htmx.
- After a change, answer with `Toast(..., "saved", "refresh")`: `saved` closes the modal, `refresh` reloads every element with `hx-trigger="refresh from:body"`.
- Report a failed htmx action with `Toast(w, msg, false)`. Don't use `http.Error`: every response except 204 is swapped into the target, errors included.
- Page data needs `.Title`; data passed to `msgs` needs `.Error` and `.Flash`. A field missing from a struct fails the render halfway through the page.
- `Secure` handles CSRF by checking request headers, so forms need no token. Change data only in non-GET handlers.
- The kit has no login. Copy the `auth-page` example for the page, and wrap private routes in your own middleware that calls `tessera.Redirect(w, r, "/login")` when there is no session.

## Templates

- Shell: `head` (needs `.Title`), `foot` (shared `#modal`/`#modal-body` + toasts), `topbar`, `authbrand`.
- Slots to override: `appname`, `brandname`, `logo`, `headextra`, `navlinks`, `navtools`.
- Helpers: `navlink (dict "Href" "Icon" "Label" "On")`, `modalhead (dict "Title" "Sub" "ID")`, `password (dict "Name" "Auto" "Required")`, `copyfield "text"`, `msgs .`, `thememenu`, `usermenu (dict "Name" "Sub" "Logout")` (add items by defining `usermenuitems`), `appmenu .` (tool launcher grid: define `apps` with `app (dict "Href" "Icon" "Label" "On")` per tool), `pagination (dict "Page" "Total" "URL")`.
- Funcs: `icon "name" "extra-class"`, `dict`, `ago`, `when`, `initials`, `hue`, `pages`, `add`, `assetv`.

## htmx patterns

- **Modal:** `hx-get="/form" hx-target="#modal-body"` opens it. On validation error re-render the form; on success `tessera.Toast(w, "Saved.", true, "saved")` closes it. Extra events fire on `<body>`: `hx-trigger="refresh from:body"`.
- **Static dialog:** `<dialog id="x" class="sheet">` (or `class="drawer"`), opened by `data-dialog="x"`, closed by `data-close`. On the dialog: `data-open` (open on load), `data-lock` (no Escape/backdrop close), `data-back="/url"`.
- **Polling:** `<section data-poll hx-get="/tiles" hx-trigger="every 2s">` + `if tessera.Unchanged(w, r, version) { return }` in the handler. Menus inside need `x-bind:data-armed="open"`.
- **Fire-and-forget button:** `hx-post="/x" hx-swap="none" hx-disabled-elt="this"` (shows a spinner) and answer with `tessera.Toast`.
- `data-rise` on a swap target animates new content in.

## Components (classes)

- Layout: `wrap pagehead stack row cols split span grow center`; `card pad`, `grid` of `tile`s, `ibox`, `empty`, section card `card acard` with `header` + `abody`, `withside sidenav`; settings section `card pad split` with a `sechead` beside the form.
- Buttons: `btn` + `primary ghost danger danger-text icon sm block`; label text in `<span class="lbl">` so it hides on phones beside an icon. Icon-only buttons need `aria-label`.
- Labels: `chip` (+ `ok warn fail`), `pill` with `<i></i>` dot (+ `ok live warn blink fail`), `badge`, wrapped in `tags`.
- Forms: `<label>Text <input></label>` inside `form.stack`/`cols`; `check`, `opt`, `hint`, `hint err` + `aria-invalid`, `seg segs` (segmented), `input.switch`, `inline` (field + button), `otp`, `pw`, `more`, `actions` (button row).
- Messages: `msg info|ok|warn|error` with `{{icon}}<div><b>Title</b><p>…</p></div>`.
- Lists: `rows lines log steps codes list`, `kv`, `table` inside a card.
- Other: `avatar av-N sm avatars`, `tabs` (Alpine `tabs`), `acc` (accordion), `crumbs`, `pages`, `stats stat delta`, `progress skel`, `[data-tip]` tooltip, `scroll sm lg` (scroll area: capped height, fading edges; add `tabindex="0" role="region" aria-label`), `prose kbd`.
- Alpine components: `confirm` (two-step delete, also drives `dropdown` + `menulist`), `tabs`, `reveal`, `copy`, `toasts`.

Two-step delete and dropdown:

```html
<span class="confirm" x-data="confirm" x-on:click.outside="close()">
  <button type="button" class="btn ghost danger-text" x-show="!open" x-on:click="toggle()">Delete</button>
  <span class="row" x-show="open" x-cloak>
    <button class="btn danger" hx-post="/delete" hx-swap="none" x-on:click="close()">Delete for good</button>
    <button type="button" class="btn ghost" x-on:click="close()">Keep</button>
  </span>
</span>

<div class="dropdown" x-data="confirm" x-on:click.outside="close()" x-on:keydown.escape.stop="esc()">
  <button type="button" class="btn" x-on:click="toggle()" x-bind:aria-expanded="open" aria-haspopup="menu">More {{icon "chevdown"}}</button>
  <div class="menulist" role="menu" x-show="open" x-cloak>
    <button type="button" role="menuitem" x-on:click="close()">{{icon "restart"}}Restart</button>
    <button type="button" role="menuitem" class="danger" x-on:click="close()">{{icon "trash"}}Delete</button>
  </div>
</div>
```

## Example files

`docs/examples/<name>.html` in the module has the exact markup for: `accordion alert app-menu auth-page avatar avatar-group breadcrumbs button-block button-icon button-sizes button-variants card card-section chips codes confirm copy copy-shell dialog-htmx dialog-static drawer dropdown empty form form-fieldset form-inline form-messages form-more form-states kv layout lines log more pagination palette-menu password pills poll progress prose rows scroll-area segmented settings sidenav skeleton spinner-button spinner-swap stats steps switch table tabs theme-menu tile toast tooltip topbar-page user-menu`. Their `/demo/...` URLs exist only in the docs site; point them at your own handlers. For more whole pages, read `example/pages.html` and `example/main.go`.

## Go API

`Templates(extra)`, `Funcs()`, `Static()`, `Secure(h)`, `Render(w, t, code, name, data)`, `Toast(w, msg, ok, events...)`, `Unchanged(w, r, version) bool`, `Redirect(w, r, url)`, `Icon(name, class...)`, `Icons`, `Pages(cur, total) []int` (0 = gap), `Ago`, `When`, `Initials`, `Hue`, `CSP`, `ThemeJS`, `Version`.

## Before you finish

Render every page you touched once (a test with `httptest` that checks for 200 and a trailing `</html>` catches template errors and bad icon names), and check the browser console for CSP violations.
