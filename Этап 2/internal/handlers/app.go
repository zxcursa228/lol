// Package handlers содержит HTTP-обработчики.
package handlers

import (
	"sync"

	"spendtracker/internal/models"
)

// App хранит состояние приложения. Траты лежат в срезе в памяти:
// после перезапуска сервера они пропадают (до этапа 3, где появится база данных).
type App struct {
	Render *Renderer

	// Обработчики HTTP выполняются в разных горутинах одновременно,
	// поэтому доступ к общему срезу защищён мьютексом.
	mu       sync.Mutex
	expenses []models.Expense
	nextID   int
}

func NewApp(r *Renderer) *App {
	return &App{Render: r, nextID: 1}
}

// add добавляет трату в срез и присваивает ей ID.
func (a *App) add(e models.Expense) {
	a.mu.Lock()
	defer a.mu.Unlock()
	e.ID = a.nextID
	a.nextID++
	a.expenses = append(a.expenses, e)
}

// all возвращает копию среза (чтобы шаблон не работал с данными под гонкой).
func (a *App) all() []models.Expense {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]models.Expense, len(a.expenses))
	copy(out, a.expenses)
	return out
}
