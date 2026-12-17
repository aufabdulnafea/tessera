<div align="center">

# ◯ Tessera

**A small, calm UI kit for Go + htmx + Alpine.**<br>
CSS, JS, vendored htmx and Alpine (CSP build), base templates, icons and server helpers. Everything is embedded, so it adds no files to deploy and no build step.

[![Go Reference](https://pkg.go.dev/badge/github.com/aufabdulnafea/tessera.svg)](https://pkg.go.dev/github.com/aufabdulnafea/tessera)
[![CI](https://github.com/aufabdulnafea/tessera/actions/workflows/ci.yml/badge.svg)](https://github.com/aufabdulnafea/tessera/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![No build step](https://img.shields.io/badge/build_step-none-success)
![htmx 2](https://img.shields.io/badge/htmx-2.0-3366cc)
![Alpine 3](https://img.shields.io/badge/Alpine.js-3.17-77c1d2)

<br>

<img src=".github/screenshots/hero.png" alt="The Tessera starter app in light and dark themes: device cards, buttons, chips and pills" width="100%">

<sub>The starter app in <code>example/</code>, light and dark.</sub>

</div>

## Why Tessera

| | |
|---|---|
| 📦 **One Go module** | Stylesheet, JS, htmx, Alpine, templates and icons are embedded. `go get` and you're done. No npm, no bundler. |
| 🌗 **Light and dark** | Both themes from one set of CSS variables, applied before first paint. Change one variable to rebrand. |
| 📱 **Phone-first** | Dialogs become draggable bottom sheets, the top bar becomes a swipeable tab bar, and layouts stack. |
| 🔒 **Strict CSP by default** | `tessera.Secure` sets CSP, security headers and CSRF checks. No inline scripts or styles. |
| ⚡ **htmx-native** | Modals, toasts, polling and redirects all work with plain HTML attributes and a few Go helpers. |
| 🤖 **Agent-ready** | Ships a skill that teaches Claude Code, Cursor, Codex and others to build with the kit. |

## Quick start

```sh
go get github.com/aufabdulnafea/tessera
```

Try it from a clone:

```sh
go run ./docs           # documentation site: http://localhost:8080 (ADDR=:9000 to change)
OUT=_site BASE=/tessera go run ./docs  # the same site as static files, as deployed to GitHub Pages
go run ./example        # a small starter app using the kit
```

## Screenshots

<table>
  <tr>
    <td width="50%"><img src=".github/screenshots/app-light.png" alt="Starter app, light theme"></td>
    <td width="50%"><img src=".github/screenshots/app-dark.png" alt="Starter app, dark theme"></td>
  </tr>
  <tr>
    <td align="center"><sub>Tiles, buttons, chips and pills in light mode</sub></td>
    <td align="center"><sub>The same page in dark mode</sub></td>
  </tr>
  <tr>
    <td><img src=".github/screenshots/login-light.png" alt="Sign-in page"></td>
    <td><img src=".github/screenshots/lists-light.png" alt="Lists page"></td>
  </tr>
  <tr>
    <td align="center"><sub>Auth page with password toggle</sub></td>
    <td align="center"><sub>Rows, lines and activity logs</sub></td>
  </tr>
</table>

<p align="center">
  <img src=".github/screenshots/phone-light.png" alt="Starter app on a phone, light" width="260">
  &nbsp;&nbsp;
  <img src=".github/screenshots/phone-dark.png" alt="Forms on a phone, dark, with the bottom tab bar" width="260">
  <br>
  <sub>On phones the nav becomes a bottom tab bar and forms stack.</sub>
</p>

## Documenting a component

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
| Templates (`components.html`) | `head`, `foot` (htmx modal + toasts), `topbar` + `navlink` (bottom tab bar with swipe on phones), `thememenu`, `palettemenu` (override `palettes` with `palette "name"`), `usermenu` (override `usermenuitems`), `appmenu` (Google-style tool launcher; override `apps` with `app` tiles), `authbrand`, `msgs`, `copyfield`, `password`, `modalhead`, `pagination`. Slots to override: `appname`, `brandname`, `logo`, `headextra`, `navlinks`, `navtools` |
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
- **To theme an app, override the variables in your own CSS**, for example `:root{--accent:light-dark(#0a7,#5d9)}`, or define a palette `[data-palette=mine]{...}` and switch to it with `data-palette-set="mine"` buttons. The docs' theme builder writes the CSS for you.
- **Your own static files need their own cache busting.** `assetv` only covers the kit's files.

## License

[MIT](LICENSE). The vendored [htmx](https://github.com/bigskysoftware/htmx) (2.0.11, 0BSD) and [Alpine.js](https://github.com/alpinejs/alpine) (3.17.6, MIT) in `static/` keep their own licenses.
