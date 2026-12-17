---
name: tessera
description: Build server-rendered Go + htmx + Alpine apps with the github.com/aufabdulnafea/tessera component kit. Use when a Go project imports github.com/aufabdulnafea/tessera, or the user asks for pages, forms, dialogs, toasts, tiles, menus or other UI in a tessera app.
---

# Tessera

One Go module with the CSS, JS, vendored htmx and Alpine (CSP build), base templates, icons and server helpers. Everything is embedded: no npm, no bundler, no Tailwind, no build step. Pages are Go `html/template`s; htmx swaps fragments; the server answers with HTML, a toast or a redirect.

Full docs with live examples: `go run ./docs` in the tessera repo, then http://localhost:8080. Every component page shows the exact markup. When unsure of a component's markup, read `docs/examples/<name>.html` in the module (`go env GOMODCACHE`/github.com/aufabdulnafea/tessera@*/docs/examples) and copy it.

## Hard rules

1. **Strict CSP.** No inline `<script>`, no `style=""`, no `on*=""` handlers. Alpine is the CSP build: markup may only call methods/read properties of components registered with `Alpine.data(...)` (`x-on:click="toggle()"`, `x-show="open"`), not arbitrary JS expressions. Put app JS in a file loaded by the `headextra` slot.
2. **Don't write CSS for what the kit has.** Use its classes (below). Theme by overriding variables in your own CSS: `:root{--accent:light-dark(#0a7,#5d9)}`, or a named palette `[data-palette=mine]{--accent:...;--r:8px}` set on `<html>` or picked with `data-palette-set="mine"` buttons (built in: blue green rose orange violet); `{{template "palettemenu"}}` in navtools lets people pick. Palettes can set any variable, including `--bg --card --fg --muted --font --mono --shadow --primary`.
3. **Use `{{icon "name"}}` for icons**; an unknown name fails the render. Add icons at startup: `tessera.Icons["name"] = "<path d=…/>"`. Names: `activity alert alertcircle archive arrowdown arrowleft arrowright arrowup arrowupright at ban battery bell bluetooth book bookmark box briefcase building bulb calendar camera card cart chart chat check checkcircle chevdown chevleft chevright chevsleft chevsright chevup chevupdown clipboard clock cloud code columns contrast copy cpu database dots dotsv download drive edit external eye eyeoff file filetext filter flag folder gear globe grid hash headphones heart help history home hourglass image inbox info key keyboard laptop layers link list loader lock login logout mail map maximize menu message mic minimize minus monitor moon mute navigation network paperclip pause phone pie pin play plug plus pluscircle power printer qr redo refresh repeat restart router rss save search send server share shield shieldcheck sidebar signal sliders smile sort sparkle star stop sun table tablet tag terminal thermometer thumbdown thumbup timer trash trenddown trendup tv undo unlock upload user userplus users video volume wifi wifioff x xcircle zap zoomin zoomout`.
4. **Server answers htmx requests with** `tessera.Render` (HTML), `tessera.Toast` (204 + toast), `tessera.Redirect`, or `tessera.Unchanged` (204 for polls).
5. Extra origins (images, fonts) need `tessera.CSP += "; img-src 'self' https://…"` before serving.
6. Your own static files need their own cache busting; `assetv` only covers the kit's.

## Setup

```go
//go:embed *.html
var pages embed.FS

t := template.Must(tessera.Templates(nil).ParseFS(pages, "*.html"))
mux := http.NewServeMux()
mux.Handle("GET /ui/", tessera.Static())
mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
	tessera.Render(w, t, 200, "home", page{Title: "Home"})
})
http.ListenAndServe(":8080", tessera.Secure(mux))
```

```html
{{define "appname"}}MyApp{{end}}
{{define "brandname"}}My<b>App</b>{{end}}
{{define "navlinks"}}{{template "navlink" (dict "Href" "/" "Icon" "home" "Label" "Home" "On" (eq .Title "Home"))}}{{end}}
{{define "headextra"}}<link rel="stylesheet" href="/static/app.css"><script src="/static/app.js" defer></script>{{end}}

{{define "home"}}{{template "head" .}}{{template "topbar" .}}
<main class="wrap">
  <div class="pagehead"><div><h1>Home</h1><p class="muted">Subtitle.</p></div>
    <div class="row"><button class="btn primary" hx-get="/new" hx-target="#modal-body">{{icon "plus"}}<span class="lbl">Add</span></button></div></div>
  <section class="card pad stack">…</section>
</main>
{{template "foot" .}}{{end}}
```

Page data needs `.Title`; give it `.Error`/`.Flash` to use `{{template "msgs" .}}`.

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

## Go API

`Templates(extra)`, `Funcs()`, `Static()`, `Secure(h)`, `Render(w, t, code, name, data)`, `Toast(w, msg, ok, events...)`, `Unchanged(w, r, version) bool`, `Redirect(w, r, url)`, `Icon(name, class...)`, `Icons`, `Pages(cur, total) []int` (0 = gap), `Ago`, `When`, `Initials`, `Hue`, `CSP`, `ThemeJS`, `Version`.

## Before you finish

Render every page you touched once (a test with `httptest` that checks for 200 and a trailing `</html>` catches template errors and bad icon names), and check the browser console for CSP violations.
