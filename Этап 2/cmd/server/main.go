package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"

	"spendtracker/internal/handlers"
	"spendtracker/web"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	renderer, err := handlers.NewRenderer(web.FS)
	if err != nil {
		log.Fatalf("шаблоны: %v", err)
	}
	app := handlers.NewApp(renderer)

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Этап 1
	mux.HandleFunc("GET /ping", app.Ping)
	mux.HandleFunc("GET /about", app.About)

	// Этап 2
	mux.HandleFunc("GET /{$}", app.Index)
	mux.HandleFunc("GET /expenses", app.ExpensesList)
	mux.HandleFunc("GET /expenses/new", app.ExpenseNew)
	mux.HandleFunc("POST /expenses", app.ExpenseCreate)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	log.Printf("сервер запущен: http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
