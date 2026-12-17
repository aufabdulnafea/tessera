// Package tessera is the shared look of Go + htmx + Alpine apps: CSS, JS, vendored htmx and Alpine (CSP build),
// base templates, icons and the server helpers they rely on.
//
//	t := template.Must(tessera.Templates(nil).ParseFS(appFS, "*.html"))
//	mux.Handle("GET /ui/", tessera.Static())
//	http.ListenAndServe(":8080", tessera.Secure(mux))
package tessera

import (
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed static components.html
var files embed.FS

// Version changes with the kit's static files; the templates add it to asset URLs so browsers never mix old and new.
var Version = func() string {
	h := fnv.New32a()
	for _, f := range []string{"static/ui.css", "static/ui.js", "static/htmx.min.js", "static/alpine.min.js"} {
		b, err := files.ReadFile(f)
		if err != nil {
			panic(err)
		}
		h.Write(b)
	}
	return strconv.FormatUint(uint64(h.Sum32()), 36)
}()

// ThemeJS runs inline in <head> so the saved theme and palette apply before first paint; CSP allows it by hash.
// It also picks up the slide direction (and finger offset) a tab switch left in sessionStorage.
const ThemeJS = `try{var r=document.documentElement,t=localStorage.getItem('theme');if(t==='light'||t==='dark')r.dataset.theme=t;var p=localStorage.getItem('palette');if(p)r.dataset.palette=p;var v=(sessionStorage.getItem('vt')||'').split(' ');sessionStorage.removeItem('vt');if(Date.now()-v[1]<5e3){r.dataset.dir=v[0];r.style.setProperty('--dx',(+v[2]||0)+'px')}}catch(e){}`

// CSP is the Content-Security-Policy Secure sends. Extend it before serving if your app needs more
// (e.g. img-src for external images). No inline scripts or styles: that's why Alpine is the CSP build.
var CSP = "default-src 'none'; script-src 'self' 'sha256-" + func() string {
	h := sha256.Sum256([]byte(ThemeJS))
	return base64.StdEncoding.EncodeToString(h[:])
}() + "'; style-src 'self'; img-src 'self' data:; manifest-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// Funcs are the template functions the components use; they're also handy in app templates.
func Funcs() template.FuncMap {
	return template.FuncMap{
		"assetv":   func() string { return Version },
		"themejs":  func() template.JS { return ThemeJS },
		"icon":     Icon,
		"dict":     dict,
		"ago":      Ago,
		"when":     When,
		"initials": Initials,
		"hue":      Hue,
		"pages":    Pages,
		"add":      func(a, b int) int { return a + b },
	}
}

// Templates returns the kit's components, parsed with Funcs plus extra. Parse your own templates on top;
// they may redefine "appname", "brandname", "logo", "headextra", "navlinks" and "navtools".
func Templates(extra template.FuncMap) *template.Template {
	f := Funcs()
	for k, v := range extra {
		f[k] = v
	}
	return template.Must(template.New("").Funcs(f).ParseFS(files, "components.html"))
}

// Static serves the kit's CSS and JS. Mount it at /ui/: mux.Handle("GET /ui/", tessera.Static()).
func Static() http.Handler {
	sub, _ := fs.Sub(files, "static")
	fsrv := http.StripPrefix("/ui/", http.FileServerFS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cc := "public, max-age=3600"
		if r.URL.Query().Has("v") { // versioned URLs change whenever the file does
			cc = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cc)
		fsrv.ServeHTTP(w, r)
	})
}

// Secure adds the CSP and other security headers, and rejects cross-site form posts (CSRF) by Sec-Fetch-Site/Origin.
func Secure(h http.Handler) http.Handler {
	h = http.NewCrossOriginProtection().Handler(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Content-Security-Policy", CSP)
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "same-origin") // not no-referrer: that makes browsers send "Origin: null" on form posts, failing the CSRF check over plain http
		hd.Set("Cross-Origin-Opener-Policy", "same-origin")
		hd.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.ServeHTTP(w, r)
	})
}

// Render executes template name as an uncached HTML page or fragment.
func Render(w http.ResponseWriter, t *template.Template, code int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

// Toast answers an htmx request with no content and a toast. Each extra name is fired as a DOM event on body:
// "saved" closes the modal; anything else can drive hx-trigger="myevent from:body".
func Toast(w http.ResponseWriter, msg string, ok bool, events ...string) {
	ev := map[string]any{"toast": map[string]any{"msg": msg, "ok": ok}}
	for _, e := range events {
		ev[e] = true
	}
	b, _ := json.Marshal(ev)
	w.Header().Set("HX-Trigger", string(b))
	w.WriteHeader(http.StatusNoContent)
}

// Unchanged serves a data-poll element: it tags the response with version and, when the element already
// shows that version, answers 204 so htmx leaves it alone. Render the fragment only when it returns false.
func Unchanged(w http.ResponseWriter, r *http.Request, version string) bool {
	w.Header().Set("X-Version", version)
	if r.Header.Get("X-Version") == version {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// Redirect sends the browser to url: with HX-Redirect for htmx requests, which would otherwise swap the page in.
func Redirect(w http.ResponseWriter, r *http.Request, url string) {
	if r.Header.Get("HX-Request") != "" {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, errors.New("dict: odd number of arguments")
	}
	m := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
		}
		m[k] = kv[i+1]
	}
	return m, nil
}

// Ago says how long ago t was: "just now", "5m ago", "Jan 2".
func Ago(t time.Time) string {
	d := time.Since(t).Round(time.Second)
	switch {
	case d < 10*time.Second:
		return "just now"
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s ago"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m ago"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h ago"
	}
	return t.Format("Jan 2")
}

// When names an upcoming time: "today 07:30", "Mon 07:30", "Jan 2 07:30".
func When(t time.Time) string {
	if time.Until(t) < 24*time.Hour && t.Day() == time.Now().Day() {
		return "today " + t.Format("15:04")
	}
	if time.Until(t) < 7*24*time.Hour {
		return t.Format("Mon 15:04")
	}
	return t.Format("Jan 2 15:04")
}

// Initials gives an avatar's letters: "jane.doe" is "JD", "admin" is "A".
func Initials(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == ' ' || r == '@' })
	out := ""
	for _, p := range parts[:min(len(parts), 2)] {
		out += strings.ToUpper(string([]rune(p)[:1]))
	}
	return out
}

// Hue picks one of the 8 avatar colours (.av-0 … .av-7), the same one for a name every time.
func Hue(name string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(name))
	return h.Sum32() % 8
}

// Pages lists the page numbers a pagination bar shows for page cur of total: the first, the last and the
// neighbours of cur, with 0 where a run of pages is left out. Pages(6, 12) is [1 0 5 6 7 0 12].
func Pages(cur, total int) []int {
	var out []int
	for i := 1; i <= total; i++ {
		if i == 1 || i == total || (i >= cur-1 && i <= cur+1) || (cur <= 4 && i <= 5) || (cur >= total-3 && i > total-5) {
			out = append(out, i)
		} else if out[len(out)-1] != 0 {
			out = append(out, 0)
		}
	}
	return out
}
