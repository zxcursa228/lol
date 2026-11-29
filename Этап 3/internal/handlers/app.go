package handlers

import (
	"log"
	"net/http"

	"spendtracker/internal/repository"
)

type App struct {
	Expenses *repository.ExpenseRepository
	Render   *Renderer
}

func (a *App) serverError(w http.ResponseWriter, err error) {
	log.Printf("ошибка: %v", err)
	http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
}
