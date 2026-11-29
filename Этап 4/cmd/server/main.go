package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"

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
		Render:     renderer,
	}

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", app.Ping)
	mux.HandleFunc("GET /about", app.About)

	mux.HandleFunc("GET /{$}", app.Index)
	mux.HandleFunc("GET /expenses", app.ExpensesList)
	mux.HandleFunc("GET /expenses/new", app.ExpenseNew)
	mux.HandleFunc("POST /expenses", app.ExpenseCreate)
	mux.HandleFunc("GET /expenses/{id}/edit", app.ExpenseEdit)
	mux.HandleFunc("POST /expenses/{id}", app.ExpenseUpdate)
	mux.HandleFunc("POST /expenses/{id}/delete", app.ExpenseDelete)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	log.Printf("сервер запущен: http://localhost:%s (база: %s)", port, dbPath)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
