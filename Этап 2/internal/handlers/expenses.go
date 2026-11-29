package handlers

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"spendtracker/internal/models"
)

const dateLayout = "2006-01-02"

type listPage struct {
	Expenses []models.Expense
	Total    float64
}

// ExpensesList показывает таблицу трат (новые даты сверху).
func (a *App) ExpensesList(w http.ResponseWriter, r *http.Request) {
	list := a.all()
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Date != list[j].Date {
			return list[i].Date > list[j].Date
		}
		return list[i].ID > list[j].ID
	})
	var total float64
	for _, e := range list {
		total += e.Amount
	}
	a.page(w, http.StatusOK, "expenses.html", "Мои траты", listPage{Expenses: list, Total: total})
}

// formPage — данные страницы с формой; при ошибке форма показывается снова
// с уже введёнными значениями.
type formPage struct {
	Amount, Description, Date string
	Errors                    []string
}

// ExpenseNew отдаёт пустую форму (GET /expenses/new).
func (a *App) ExpenseNew(w http.ResponseWriter, r *http.Request) {
	a.page(w, http.StatusOK, "expense_new.html", "Новая трата",
		formPage{Date: time.Now().Format(dateLayout)})
}

// ExpenseCreate принимает форму (POST /expenses).
func (a *App) ExpenseCreate(w http.ResponseWriter, r *http.Request) {
	// ParseForm разбирает тело запроса; FormValue достаёт отдельные поля.
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректная форма", http.StatusBadRequest)
		return
	}
	f := formPage{
		Amount:      strings.TrimSpace(r.FormValue("amount")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Date:        strings.TrimSpace(r.FormValue("date")),
	}

	var errs []string
	amount, err := strconv.ParseFloat(strings.ReplaceAll(f.Amount, ",", "."), 64)
	switch {
	case err != nil || math.IsNaN(amount) || math.IsInf(amount, 0):
		errs = append(errs, "Сумма должна быть числом")
	case amount <= 0:
		errs = append(errs, "Сумма должна быть больше нуля")
	case amount > 1e9:
		errs = append(errs, "Слишком большая сумма")
	}
	if f.Description == "" {
		errs = append(errs, "Введите описание")
	} else if utf8.RuneCountInString(f.Description) > 200 {
		errs = append(errs, "Описание не длиннее 200 символов")
	}
	if _, err := time.Parse(dateLayout, f.Date); err != nil {
		errs = append(errs, "Укажите дату в формате ГГГГ-ММ-ДД")
	}

	if len(errs) > 0 {
		f.Errors = errs
		a.page(w, http.StatusUnprocessableEntity, "expense_new.html", "Новая трата", f)
		return
	}

	a.add(models.Expense{
		Amount:      math.Round(amount*100) / 100,
		Description: f.Description,
		Date:        f.Date,
	})

	// Post/Redirect/Get: отвечаем redirect'ом, а не страницей. Если пользователь
	// обновит страницу, браузер повторит безопасный GET, а не отправку формы.
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
