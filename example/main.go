// Command example is a gallery of every tessera component, and a template for new apps.
//
//	go run ./example   # then open http://localhost:8080
package main

import (
	"cmp"
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/aufabdulnafea/tessera"
)

//go:embed pages.html
var pagesFS embed.FS

type page struct {
	Title, Error, Flash string
	Name                string
	Now                 time.Time
	Tiles               []tile
}

type tile struct {
	Name, Sub, State, Label string
	Live                    bool
}

var started = time.Now()

func tiles() []tile {
	// the middle tile flips every 10 seconds, to show polling at work
	odd := int(time.Since(started).Seconds())/10%2 == 1
	t := []tile{
		{"Build server", "10.0.0.4", "ok", "Online", true},
		{"Backup NAS", "10.0.0.9", "", "Offline", false},
		{"Media box", "10.0.0.12", "warn", "Starting", false},
	}
	if odd {
		t[1].State, t[1].Label, t[1].Live = "ok", "Online", true
	}
	return t
}

func main() {
	addr := cmp.Or(os.Getenv("ADDR"), ":8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, newApp()))
}

func newApp() http.Handler {
	t := template.Must(tessera.Templates(nil).ParseFS(pagesFS, "pages.html"))
	render := func(name string, p page) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			p.Now = time.Now()
			if name == "home" {
				p.Tiles = tiles()
			}
			tessera.Render(w, t, http.StatusOK, name, p)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("GET /ui/", tessera.Static())
	mux.HandleFunc("GET /{$}", render("home", page{Title: "Home"}))
	mux.HandleFunc("GET /forms", render("forms", page{Title: "Forms"}))
	mux.HandleFunc("GET /lists", render("lists", page{Title: "Lists"}))
	mux.HandleFunc("GET /login", render("login", page{Title: "Log in"}))
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("username") == "" || r.FormValue("password") == "" {
			tessera.Render(w, t, http.StatusUnprocessableEntity, "login", page{Title: "Log in", Error: "Enter a username and password."})
			return
		}
		tessera.Redirect(w, r, "/")
	})

	// polled every 2s; answers 204 while nothing changed
	mux.HandleFunc("GET /tiles", func(w http.ResponseWriter, r *http.Request) {
		tl := tiles()
		if tessera.Unchanged(w, r, strconv.FormatBool(tl[1].Live)) {
			return
		}
		tessera.Render(w, t, http.StatusOK, "tiles", page{Tiles: tl})
	})
	mux.HandleFunc("POST /toast", func(w http.ResponseWriter, r *http.Request) {
		ok := r.FormValue("ok") != ""
		msg := "Something went wrong."
		if ok {
			msg = "Saved."
		}
		tessera.Toast(w, msg, ok)
	})
	mux.HandleFunc("POST /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		tessera.Toast(w, "Done after 1.5 s.", true)
	})
	// the modal: GET renders the form into #modal-body, which opens it; a valid POST closes it with "saved"
	mux.HandleFunc("GET /modal", render("modalform", page{}))
	mux.HandleFunc("POST /modal", func(w http.ResponseWriter, r *http.Request) {
		name := r.FormValue("name")
		if name == "" {
			tessera.Render(w, t, http.StatusOK, "modalform", page{Error: "Give it a name."})
			return
		}
		tessera.Toast(w, "Added "+name+".", true, "saved")
	})

	return tessera.Secure(mux)
}
