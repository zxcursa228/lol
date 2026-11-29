package handlers

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"spendtracker/internal/repository"
)

func csvSafe(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func (a *App) ExpensesExport(w http.ResponseWriter, r *http.Request) {
	list, err := a.Expenses.GetAll(repository.ExpenseFilter{UserID: uid(r)})
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	var buf bytes.Buffer
	buf.WriteString("\uFEFF")
	cw := csv.NewWriter(&buf)
	cw.Write([]string{"Дата", "Категория", "Описание", "Сумма"})
	for _, e := range list {
		cw.Write([]string{
			e.Date,
			csvSafe(e.CategoryName),
			csvSafe(e.Description),
			strconv.FormatFloat(e.Amount, 'f', 2, 64),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		a.serverError(w, r, err)
		return
	}

	filename := "expenses-" + time.Now().Format(dateLayout) + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Write(buf.Bytes())
}
