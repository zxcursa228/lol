package handlers

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"spendtracker/internal/models"
	"spendtracker/internal/repository"
)

const dateLayout = "2006-01-02"

// ---------- список ----------

type listPage struct {
	Expenses []models.Expense
	Total    float64
}

func (a *App) ExpensesList(w http.ResponseWriter, r *http.Request) {
	list, err := a.Expenses.GetAll()
	if err != nil {
		a.serverError(w, err)
		return
	}
	var total float64
	for _, e := range list {
		total += e.Amount
	}
	a.page(w, http.StatusOK, "expenses.html", "Мои траты", listPage{Expenses: list, Total: total})
}

type formPage struct {
	Heading, Action           string
	Amount, Description, Date string
	Errors                    []string
}

func validate(amountRaw, description, date string) (models.Expense, []string) {
	var errs []string
	e := models.Expense{Description: description, Date: date}

	amount, err := strconv.ParseFloat(strings.ReplaceAll(amountRaw, ",", "."), 64)
	switch {
	case err != nil || math.IsNaN(amount) || math.IsInf(amount, 0):
		errs = append(errs, "Сумма должна быть числом")
	case amount <= 0:
		errs = append(errs, "Сумма должна быть больше нуля")
	case amount > 1e9:
		errs = append(errs, "Слишком большая сумма")
	default:
		e.Amount = math.Round(amount*100) / 100
	}

	if description == "" {
		errs = append(errs, "Введите описание")
	} else if utf8.RuneCountInString(description) > 200 {
		errs = append(errs, "Описание не длиннее 200 символов")
	}

	if _, err := time.Parse(dateLayout, date); err != nil {
		errs = append(errs, "Укажите дату в формате ГГГГ-ММ-ДД")
	}
	return e, errs
}

func readForm(r *http.Request) (amount, description, date string, err error) {
	if err = r.ParseForm(); err != nil {
		return
	}
	return strings.TrimSpace(r.FormValue("amount")),
		strings.TrimSpace(r.FormValue("description")),
		strings.TrimSpace(r.FormValue("date")), nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (a *App) ExpenseNew(w http.ResponseWriter, r *http.Request) {
	a.page(w, http.StatusOK, "expense_form.html", "Новая трата", formPage{
		Heading: "Новая трата",
		Action:  "/expenses",
		Date:    time.Now().Format(dateLayout),
	})
}

func (a *App) ExpenseCreate(w http.ResponseWriter, r *http.Request) {
	amountRaw, description, date, err := readForm(r)
	if err != nil {
		http.Error(w, "Некорректная форма", http.StatusBadRequest)
		return
	}
	e, errs := validate(amountRaw, description, date)
	if len(errs) > 0 {
		a.page(w, http.StatusUnprocessableEntity, "expense_form.html", "Новая трата", formPage{
			Heading: "Новая трата", Action: "/expenses",
			Amount: amountRaw, Description: description, Date: date, Errors: errs,
		})
		return
	}
	if err := a.Expenses.Create(&e); err != nil {
		a.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther) // Post/Redirect/Get
}

func (a *App) ExpenseEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	e, err := a.Expenses.GetByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, err)
		return
	}
	a.page(w, http.StatusOK, "expense_form.html", "Редактирование", formPage{
		Heading:     "Редактирование траты",
		Action:      "/expenses/" + strconv.FormatInt(id, 10),
		Amount:      strconv.FormatFloat(e.Amount, 'f', 2, 64),
		Description: e.Description,
		Date:        e.Date,
	})
}

func (a *App) ExpenseUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	amountRaw, description, date, err := readForm(r)
	if err != nil {
		http.Error(w, "Некорректная форма", http.StatusBadRequest)
		return
	}
	e, errs := validate(amountRaw, description, date)
	if len(errs) > 0 {
		a.page(w, http.StatusUnprocessableEntity, "expense_form.html", "Редактирование", formPage{
			Heading: "Редактирование траты", Action: "/expenses/" + strconv.FormatInt(id, 10),
			Amount: amountRaw, Description: description, Date: date, Errors: errs,
		})
		return
	}
	e.ID = id
	if err := a.Expenses.Update(&e); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		a.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (a *App) ExpenseDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := a.Expenses.Delete(id); err != nil && !errors.Is(err, repository.ErrNotFound) {
		a.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
