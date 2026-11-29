package handlers

import (
	"sync"

	"spendtracker/internal/models"
)

type App struct {
	Render *Renderer
 
	mu       sync.Mutex
	expenses []models.Expense
	nextID   int
}

func NewApp(r *Renderer) *App {
	return &App{Render: r, nextID: 1}
}

func (a *App) add(e models.Expense) {
	a.mu.Lock()
	defer a.mu.Unlock()
	e.ID = a.nextID
	a.nextID++
	a.expenses = append(a.expenses, e)
}
 
func (a *App) all() []models.Expense {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]models.Expense, len(a.expenses))
	copy(out, a.expenses)
	return out
}
