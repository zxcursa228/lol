package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"

	"spendtracker/internal/models"
)

type PageData struct {
	Title string
	User  *models.User
	Path  string       
	Data  any
}

type Renderer struct {
	pages map[string]*template.Template
}

func NewRenderer(fsys fs.FS) (*Renderer, error) {
	files, err := fs.Glob(fsys, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	funcs := template.FuncMap{
		"money": func(v float64) string { return fmt.Sprintf("%.2f", v) },
	}
	r := &Renderer{pages: make(map[string]*template.Template)}
	for _, f := range files {

		t, err := template.New("").Funcs(funcs).ParseFS(fsys, "templates/layout.html", f)
		if err != nil {
			return nil, err
		}
		r.pages[path.Base(f)] = t
	}
	return r, nil
}

func (rn *Renderer) render(w http.ResponseWriter, status int, name string, data PageData) {
	t, ok := rn.pages[name]
	if !ok {
		http.Error(w, "шаблон не найден: "+name, http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("шаблон %s: %v", name, err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (a *App) page(w http.ResponseWriter, r *http.Request, status int, name, title string, data any) {
	u, _ := currentUser(r)
	a.Render.render(w, status, name, PageData{Title: title, User: u, Path: r.URL.Path, Data: data})
}
