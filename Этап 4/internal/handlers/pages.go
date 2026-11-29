package handlers

import "net/http"

// Index — главная страница ведёт к списку трат.
func (a *App) Index(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (a *App) About(w http.ResponseWriter, r *http.Request) {
	a.page(w, http.StatusOK, "about.html", "О проекте", nil)
}

// Ping зарегистрирован как "GET /ping" (этап 1): на другие методы ServeMux
// сам ответит 405 и заголовком Allow.
func (a *App) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("pong"))
}
