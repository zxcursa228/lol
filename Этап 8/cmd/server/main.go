package main

import (
	"io/fs"
	"log"
	"net/http"
	"time"

	"spendtracker/internal/config"
	"spendtracker/internal/db"
	"spendtracker/internal/handlers"
	"spendtracker/internal/repository"
	"spendtracker/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("конфигурация: %v", err)
	}

	conn, err := db.Open(cfg.DBPath)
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

		SessionSecret: cfg.SessionSecret,
		CookieSecure:  cfg.CookieSecure,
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
	mux.HandleFunc("GET /expenses/export.csv", auth(app.ExpensesExport))
	mux.HandleFunc("POST /expenses", auth(app.ExpenseCreate))
	mux.HandleFunc("GET /expenses/{id}/edit", auth(app.ExpenseEdit))
	mux.HandleFunc("POST /expenses/{id}", auth(app.ExpenseUpdate))
	mux.HandleFunc("POST /expenses/{id}/delete", auth(app.ExpenseDelete))
	mux.HandleFunc("GET /stats", auth(app.StatsPage))

	api := app.RequireAuthAPI
	mux.HandleFunc("GET /api/stats/by-category", api(app.APIStatsByCategory))
	mux.HandleFunc("GET /api/stats/by-month", api(app.APIStatsByMonth))

	if cfg.DebugRoutes {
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

	log.Printf("сервер запущен: http://localhost:%s (база: %s)", cfg.Port, cfg.DBPath)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
