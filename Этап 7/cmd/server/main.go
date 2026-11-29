package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"spendtracker/internal/db"
	"spendtracker/internal/handlers"
	"spendtracker/internal/repository"
	"spendtracker/web"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := getenv("PORT", "8080")
	dbPath := getenv("DB_PATH", "expenses.db")

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("база данных: %v", err)
	}
	defer conn.Close()

	renderer, err := handlers.NewRenderer(web.FS)
	if err != nil {
		log.Fatalf("шаблоны: %v", err)
	}
	app := &handlers.App{
		Expenses:   repository.NewExpenseRepository(conn),
		Categories: repository.NewCategoryRepository(conn),
		Users:      repository.NewUserRepository(conn),
		Sessions:   repository.NewSessionRepository(conn),
		Stats:      repository.NewStatsRepository(conn),
		Render:     renderer,
	}

	go func() {
		for {
			if err := app.Sessions.DeleteExpired(); err != nil {
				log.Printf("очистка сессий: %v", err)
			}
			time.Sleep(time.Hour)
		}
	}()

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", app.Ping)
	mux.HandleFunc("GET /about", app.About)
	mux.HandleFunc("GET /register", app.RegisterForm)
	mux.HandleFunc("POST /register", app.Register)
	mux.HandleFunc("GET /login", app.LoginForm)
	mux.HandleFunc("POST /login", app.Login)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	auth := app.RequireAuth
	mux.HandleFunc("GET /{$}", auth(app.Index))
	mux.HandleFunc("POST /logout", auth(app.Logout))
	mux.HandleFunc("GET /expenses", auth(app.ExpensesList))
	mux.HandleFunc("GET /expenses/new", auth(app.ExpenseNew))
	mux.HandleFunc("POST /expenses", auth(app.ExpenseCreate))
	mux.HandleFunc("GET /expenses/{id}/edit", auth(app.ExpenseEdit))
	mux.HandleFunc("POST /expenses/{id}", auth(app.ExpenseUpdate))
	mux.HandleFunc("POST /expenses/{id}/delete", auth(app.ExpenseDelete))
	mux.HandleFunc("GET /stats", auth(app.StatsPage))

	api := app.RequireAuthAPI
	mux.HandleFunc("GET /api/stats/by-category", api(app.APIStatsByCategory))
	mux.HandleFunc("GET /api/stats/by-month", api(app.APIStatsByMonth))

	if getenv("DEBUG_ROUTES", "") == "1" {
		mux.HandleFunc("GET /debug/panic", func(w http.ResponseWriter, r *http.Request) {
			panic("искусственная паника для проверки Recover")
		})
		log.Print("включён отладочный маршрут /debug/panic")
	}

	var handler http.Handler = app.WithErrorPages(mux)
	handler = app.LimitBody(handler)
	handler = app.Recover(handler)
	handler = app.WithUser(handler)
	handler = app.Logging(handler)

	log.Printf("сервер запущен: http://localhost:%s (база: %s)", port, dbPath)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
