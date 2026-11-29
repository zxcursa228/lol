package handlers

import (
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
}

func (a *App) serverError(w http.ResponseWriter, err error) {
	log.Printf("ошибка: %v", err)
	http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
}
