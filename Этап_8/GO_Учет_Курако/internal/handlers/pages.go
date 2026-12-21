package handlers

import "net/http"

func (a *App) Index(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (a *App) About(w http.ResponseWriter, r *http.Request) {
	a.page(w, r, http.StatusOK, "about.html", "О проекте", nil)
}

func (a *App) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("pong"))
}
