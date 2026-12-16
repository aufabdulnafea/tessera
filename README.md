# Tessera

[![Go Reference](https://pkg.go.dev/badge/github.com/aufabdulnafea/tessera.svg)](https://pkg.go.dev/github.com/aufabdulnafea/tessera)
[![CI](https://github.com/aufabdulnafea/tessera/actions/workflows/ci.yml/badge.svg)](https://github.com/aufabdulnafea/tessera/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A small, calm UI kit for Go + htmx + Alpine apps: CSS, JS, vendored htmx and Alpine (CSP build), base templates, icons and server helpers. Everything is embedded, so it adds no files to deploy and no build step.

```sh
go get github.com/aufabdulnafea/tessera
```

Try it from a clone:

```sh
go run ./docs           # documentation site: http://localhost:8080 (ADDR=:9000 to change)
go run ./example        # a small starter app using the kit
```

The docs site (`docs/`) is built with the kit itself. To document a component, add `examples/<name>.html`; that one file is both the live preview and the code shown under it. Add a `doc/<slug>` template to `docs/pages.html` that uses it with `{{template "example" "<name>"}}`, and list the page in `sections` in `docs/main.go`. The tests fail if an example isn't used on any page.

## AI agents

`skills/tessera/SKILL.md` teaches coding agents to build with the kit. Install it with `npx skills add aufabdulnafea/tessera`, or see the "AI agents" docs page. Update it when you add a component.

## Use it in an app

```go
//go:embed *.html
var pages embed.FS

t := template.Must(tessera.Templates(nil).ParseFS(pages, "*.html"))
mux := http.NewServeMux()
mux.Handle("GET /ui/", tessera.Static())
mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
	tessera.Render(w, t, 200, "home", struct{ Title string }{"Home"})
})
http.ListenAndServe(":8080", tessera.Secure(mux))
```

```html
{{define "appname"}}MyApp{{end}}
{{define "brandname"}}My<b>App</b>{{end}}
{{define "navlinks"}}{{template "navlink" (dict "Href" "/" "Icon" "home" "Label" "Home" "On" (eq .Title "Home"))}}{{end}}
{{define "headextra"}}<link rel="stylesheet" href="/static/app.css"><script src="/static/app.js" defer></script>{{end}}

{{define "home"}}{{template "head" .}}{{template "topbar" .}}
<main class="wrap">…</main>
{{template "foot" .}}{{end}}
```

While developing locally, before the module is pushed: `go mod edit -replace github.com/aufabdulnafea/tessera=../tessera`.

## What's in it

| | |
|---|---|
| Templates (`components.html`) | `head`, `foot` (htmx modal + toasts), `topbar` + `navlink` (bottom tab bar with swipe on phones), `thememenu`, `usermenu` (override `usermenuitems`), `authbrand`, `msgs`, `copyfield`, `password`, `modalhead`, `pagination`. Slots to override: `appname`, `brandname`, `logo`, `headextra`, `navlinks`, `navtools` |
| Template funcs | `icon "name" "extra-class"`, `dict`, `ago`, `when`, `initials`, `hue`, `pages`, `add`, `assetv`, `themejs` |
| Go helpers | `Render`, `Toast(w, msg, ok, events...)`, `Unchanged` (204 for unchanged polls), `Redirect` (htmx-aware), `Secure` (CSP, headers, CSRF), `Static`, `Pages` (page numbers for pagination), `Icons` map |
| CSS classes | layout `wrap pagehead stack row cols split span grow`; `card pad empty acard abody tile grid ibox`; `btn primary ghost danger danger-text icon sm block`; `chip pill badge tags`; `menulist dropdown confirm`; forms `check opt hint msg seg segs pw inline otp more`; lists `rows lines log steps codes list`; `avatar av-N sm avatars`; `dialog.sheet dialog.drawer modalhead modalfoot actions`; `tabs acc crumbs pages stats stat delta withside sidenav`; `msg info ok warn error`, `input.switch iconfield hint.err`, `progress skel`, `[data-tip]` tooltips, `scroll sm lg` scroll area, `prose kv kbd hr` |
| JS behaviour (`ui.js`) | theme, dialogs that animate out and become draggable bottom sheets on phones, backdrop close, menus with arrow keys, on-screen keyboard fit, tab swipe, Alpine components `confirm`, `tabs` (arrow keys), `reveal`, `copy`, `toasts` |

htmx attributes:

- `hx-target="#modal-body"` opens the modal. Answer with `tessera.Toast(w, msg, true, "saved")` to close it.
- `data-dialog="id"` opens a dialog that is already on the page, and `data-close` closes one. Add `data-open` to open it on load, `data-lock` to stop Escape and backdrop clicks closing it, and `data-back="/url"` to go to a URL when it closes.
- `data-poll` with `hx-trigger="every 2s"` skips a poll while the tab is hidden or an `x-bind:data-armed="open"` menu inside is open. Pair it with `tessera.Unchanged` on the server.
- `data-rise` on a swap target makes the new content rise in.

## Rules that come with it

- **The CSP blocks inline scripts and styles.** Alpine expressions in the markup are limited to the CSP build's syntax. Logic goes in `Alpine.data(...)` in your own JS, inside a script that `headextra` loads.
- **To theme an app, override the variables in your own CSS**, for example `:root{--accent:light-dark(#0a7,#5d9)}`.
- **Your own static files need their own cache busting.** `assetv` only covers the kit's files.

## License

[MIT](LICENSE). The vendored [htmx](https://github.com/bigskysoftware/htmx) (2.0.11, 0BSD) and [Alpine.js](https://github.com/alpinejs/alpine) (3.17.6, MIT) in `static/` keep their own licenses.
