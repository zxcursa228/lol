package handlers

import (
	"errors"
	"log"
	"net/http"

	"spendtracker/internal/repository"
)

type App struct {
	Expenses   *repository.ExpenseRepository
	Categories *repository.CategoryRepository
	Users      *repository.UserRepository
	Sessions   *repository.SessionRepository
	Stats      *repository.StatsRepository
	Render     *Renderer

	SessionSecret []byte
	CookieSecure  bool  
}

type errorData struct {
	Status  int
	Message string
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("ошибка: %s %s: %v", r.Method, r.URL.Path, err)
	a.page(w, r, http.StatusInternalServerError, "500.html", "Внутренняя ошибка сервера", nil)
}

func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	a.page(w, r, http.StatusNotFound, "404.html", "Страница не найдена", nil)
}

func (a *App) badForm(w http.ResponseWriter, r *http.Request, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		a.page(w, r, http.StatusRequestEntityTooLarge, "error.html", "Запрос слишком большой",
			errorData{Status: http.StatusRequestEntityTooLarge, Message: "Отправленные данные слишком большие."})
		return
	}
	a.page(w, r, http.StatusBadRequest, "error.html", "Некорректный запрос",
		errorData{Status: http.StatusBadRequest, Message: "Не удалось разобрать данные формы."})
}
