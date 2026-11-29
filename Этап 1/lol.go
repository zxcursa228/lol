package main  
  
import (  
    "fmt"  
    "net/http"  
)  
  
// Функция-обработчик для главной страницы  
func homeHandler(w http.ResponseWriter, r *http.Request) {  
    w.Write([]byte("Привет! Это главная страница моего сервера.\n"))  
}  
  
// Функция-обработчик для страницы /about  
func aboutHandler(w http.ResponseWriter, r *http.Request) {  
    w.Write([]byte("Это страница с описанием проекта.\n"))  
}  
  
// Функция-обработчик для маршрута /ping  
func pingHandler(w http.ResponseWriter, r *http.Request) {  
    w.Write([]byte("pong\n"))  
    w.WriteHeader(http.StatusOK)  
}  
  
func main() {  
    // Создаем сервер на порту 8080  
    http.HandleFunc("/", homeHandler)  
    http.HandleFunc("/about", aboutHandler)  
    http.HandleFunc("/ping", pingHandler)  
  
    fmt.Println("Сервер запущен на порту 8080...")  
    err := http.ListenAndServe(":8080", nil)  
    if err != nil {  
        fmt.Println("Ошибка при запуске сервера:", err)  
    }  
}  