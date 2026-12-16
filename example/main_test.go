package main

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aufabdulnafea/tessera"
)

// Every page and fragment renders, kit assets are served, and the CSP allows the inline theme script.
func TestGallery(t *testing.T) {
	app := newApp()
	get := func(path string, hdr ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		for i := 0; i < len(hdr); i += 2 {
			r.Header.Set(hdr[i], hdr[i+1])
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	for _, p := range []string{"/", "/forms", "/lists", "/login", "/modal", "/tiles", "/ui/ui.css", "/ui/ui.js", "/ui/htmx.min.js", "/ui/alpine.min.js"} {
		w := get(p)
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Fatalf("GET %s: %d %q", p, w.Code, w.Body.String())
		}
	}
	w := get("/")
	h := sha256.Sum256([]byte(tessera.ThemeJS))
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), base64.StdEncoding.EncodeToString(h[:])) {
		t.Fatal("CSP lacks the theme script hash")
	}
	if !strings.Contains(w.Body.String(), "<script>"+tessera.ThemeJS+"</script>") {
		t.Fatal("theme script was escaped or changed, so its CSP hash won't match")
	}
	if v := get("/tiles").Header().Get("X-Version"); get("/tiles", "X-Version", v).Code != http.StatusNoContent {
		t.Fatal("unchanged poll should answer 204")
	}
}

func TestToastAndCSRF(t *testing.T) {
	app := newApp()
	r := httptest.NewRequest("POST", "/modal", strings.NewReader("name=x"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || !strings.Contains(w.Header().Get("HX-Trigger"), `"saved":true`) {
		t.Fatalf("got %d %q", w.Code, w.Header().Get("HX-Trigger"))
	}
	r = httptest.NewRequest("POST", "/toast", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	app.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-site post: got %d, want 403", w.Code)
	}
}
