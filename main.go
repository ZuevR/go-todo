package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	texttemplate "text/template"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed templates/*.txt.tmpl
var textTemplatesFS embed.FS

//go:embed static
var staticFS embed.FS

type HomeData struct {
	Todos []Todo
}

type app struct {
	store    *Store
	tmpl     *template.Template
	textTmpl *texttemplate.Template
}

func newApp(store *Store) (*app, error) {
	tmpl, err := template.ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	textTmpl, err := texttemplate.ParseFS(textTemplatesFS, "templates/*.txt.tmpl")
	if err != nil {
		return nil, err
	}
	return &app{store: store, tmpl: tmpl, textTmpl: textTmpl}, nil
}

func main() {
	store, err := NewStore("todos.json")
	if err != nil {
		log.Fatal(err)
	}

	a, err := newApp(store)
	if err != nil {
		log.Fatal(err)
	}

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))

	http.HandleFunc("/", a.home)
	http.HandleFunc("/add", a.add)
	http.HandleFunc("/toggle", a.toggle)
	http.HandleFunc("/delete", a.delete)
	http.HandleFunc("/export", a.export)

	// По умолчанию сайт доступен только с этого компьютера.
	// Другой адрес: ADDR=0.0.0.0:3000 go run .
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	log.Printf("listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := HomeData{Todos: a.store.All()}

	if err := a.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Println(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func (a *app) add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	text := strings.TrimSpace(r.FormValue("text"))
	if text != "" {
		if err := a.store.Add(text); err != nil {
			log.Println(err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) toggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := a.store.Toggle(id); err != nil {
		log.Println(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := a.store.Delete(id); err != nil {
		log.Println(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) export(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="todos.txt"`)
	if err := a.textTmpl.ExecuteTemplate(w, "export.txt.tmpl", a.store.All()); err != nil {
		log.Println(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
