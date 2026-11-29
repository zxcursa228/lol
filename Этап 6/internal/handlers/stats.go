package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"spendtracker/internal/models"
)

type statsPage struct {
	Year int
}

func (a *App) StatsPage(w http.ResponseWriter, r *http.Request) {
	a.page(w, r, http.StatusOK, "stats.html", "Статистика", statsPage{Year: time.Now().Year()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("json: %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":"Внутренняя ошибка сервера"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type byCategoryResponse struct {
	From  string                 `json:"from"`
	To    string                 `json:"to"`
	Items []models.CategoryTotal `json:"items"`
	Total float64                `json:"total"`
}

func (a *App) APIStatsByCategory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, to := q.Get("from"), q.Get("to")

	if from != "" && validDate(from) == "" {
		writeJSONError(w, http.StatusBadRequest, "Некорректная дата «from», нужен формат ГГГГ-ММ-ДД")
		return
	}
	if to != "" && validDate(to) == "" {
		writeJSONError(w, http.StatusBadRequest, "Некорректная дата «to», нужен формат ГГГГ-ММ-ДД")
		return
	}

	items, err := a.Stats.ByCategory(uid(r), from, to)
	if err != nil {
		log.Printf("статистика по категориям: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	var total float64
	for _, it := range items {
		total += it.Total
	}
	writeJSON(w, http.StatusOK, byCategoryResponse{From: from, To: to, Items: items, Total: total})
}

type byMonthResponse struct {
	Year   int                 `json:"year"`
	Months []models.MonthTotal `json:"months"`
	Total  float64             `json:"total"`
}

func (a *App) APIStatsByMonth(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	if s := r.URL.Query().Get("year"); s != "" {
		y, err := strconv.Atoi(s)
		if err != nil || y < 2000 || y > 2100 {
			writeJSONError(w, http.StatusBadRequest, "Год должен быть числом от 2000 до 2100")
			return
		}
		year = y
	}

	months, err := a.Stats.ByMonth(uid(r), year)
	if err != nil {
		log.Printf("статистика по месяцам: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	var total float64
	for _, m := range months {
		total += m.Total
	}
	writeJSON(w, http.StatusOK, byMonthResponse{Year: year, Months: months, Total: total})
}
