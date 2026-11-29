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
type listFilter struct {
	CategoryID int64
	From, To   string
}

func (f listFilter) active() bool {
	return f.CategoryID != 0 || f.From != "" || f.To != ""
}

type listPage struct {
	Expenses   []models.Expense
	Total      float64
	Categories []models.Category
	Filter     listFilter
	Filtered   bool
	Warning    string
}

func validDate(s string) string {
	if _, err := time.Parse(dateLayout, s); err != nil {
		return ""
	}
	return s
}

func uid(r *http.Request) int64 {
	u, _ := currentUser(r)
	return u.ID
}

func (a *App) ExpensesList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	catID, _ := strconv.ParseInt(q.Get("category"), 10, 64)
	if catID < 0 {
		catID = 0
	}
	filter := listFilter{
		CategoryID: catID,
		From:       validDate(q.Get("from")),
		To:         validDate(q.Get("to")),
	}

	var warning string
	switch {
	case q.Get("from") != "" && filter.From == "":
		warning = "Начальная дата указана неверно — фильтр по ней не применён."
	case q.Get("to") != "" && filter.To == "":
		warning = "Конечная дата указана неверно — фильтр по ней не применён."
	case filter.From != "" && filter.To != "" && filter.From > filter.To:
		warning = "Начальная дата позже конечной — по такому диапазону трат нет."
	}

	list, err := a.Expenses.GetAll(repository.ExpenseFilter{
		UserID: uid(r), CategoryID: filter.CategoryID, From: filter.From, To: filter.To,
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	cats, err := a.Categories.GetAll()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	var total float64
	for _, e := range list {
		total += e.Amount
	}
	a.page(w, r, http.StatusOK, "expenses.html", "Мои траты", listPage{
		Expenses: list, Total: total, Categories: cats,
		Filter: filter, Filtered: filter.active(), Warning: warning,
	})
}


type formPage struct {
	Heading, Action           string
	Amount, Description, Date string
	CategoryID                int64
	Categories                []models.Category
	Errors                    []string
}

func validate(amountRaw, description, date string, categoryID int64, cats []models.Category) (models.Expense, []string) {
	var errs []string
	e := models.Expense{Description: description, Date: date, CategoryID: categoryID}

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

	if d, err := time.Parse(dateLayout, date); err != nil {
		errs = append(errs, "Укажите дату в формате ГГГГ-ММ-ДД")
	} else if d.Year() < 2000 || d.Year() > 2100 {
		errs = append(errs, "Год должен быть от 2000 до 2100")
	}

	found := false
	for _, c := range cats {
		if c.ID == categoryID {
			found = true
			break
		}
	}
	if !found {
		errs = append(errs, "Выберите категорию")
	}
	return e, errs
}

func readForm(r *http.Request) (amount, description, date string, categoryID int64, err error) {
	if err = r.ParseForm(); err != nil {
		return
	}
	categoryID, _ = strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	return strings.TrimSpace(r.FormValue("amount")),
		strings.TrimSpace(r.FormValue("description")),
		strings.TrimSpace(r.FormValue("date")),
		categoryID, nil
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (a *App) renderForm(w http.ResponseWriter, r *http.Request, status int, f formPage) {
	a.page(w, r, status, "expense_form.html", f.Heading, f)
}

func (a *App) ExpenseNew(w http.ResponseWriter, r *http.Request) {
	cats, err := a.Categories.GetAll()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.renderForm(w, r, http.StatusOK, formPage{
		Heading:    "Новая трата",
		Action:     "/expenses",
		Date:       time.Now().Format(dateLayout),
		Categories: cats,
	})
}

func (a *App) ExpenseCreate(w http.ResponseWriter, r *http.Request) {
	amountRaw, description, date, categoryID, err := readForm(r)
	if err != nil {
		a.badForm(w, r, err)
		return
	}
	cats, err := a.Categories.GetAll()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	e, errs := validate(amountRaw, description, date, categoryID, cats)
	if len(errs) > 0 {
		a.renderForm(w, r, http.StatusUnprocessableEntity, formPage{
			Heading: "Новая трата", Action: "/expenses",
			Amount: amountRaw, Description: description, Date: date,
			CategoryID: categoryID, Categories: cats, Errors: errs,
		})
		return
	}
	if err := a.Expenses.Create(uid(r), &e); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther) // Post/Redirect/Get
}
func (a *App) ExpenseEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		a.notFound(w, r)
		return
	}
	e, err := a.Expenses.GetByID(uid(r), id)
	if errors.Is(err, repository.ErrNotFound) {
		a.notFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	cats, err := a.Categories.GetAll()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.renderForm(w, r, http.StatusOK, formPage{
		Heading:     "Редактирование траты",
		Action:      "/expenses/" + strconv.FormatInt(id, 10),
		Amount:      strconv.FormatFloat(e.Amount, 'f', 2, 64),
		Description: e.Description,
		Date:        e.Date,
		CategoryID:  e.CategoryID,
		Categories:  cats,
	})
}

func (a *App) ExpenseUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		a.notFound(w, r)
		return
	}
	amountRaw, description, date, categoryID, err := readForm(r)
	if err != nil {
		a.badForm(w, r, err)
		return
	}
	cats, err := a.Categories.GetAll()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	e, errs := validate(amountRaw, description, date, categoryID, cats)
	if len(errs) > 0 {
		a.renderForm(w, r, http.StatusUnprocessableEntity, formPage{
			Heading: "Редактирование траты", Action: "/expenses/" + strconv.FormatInt(id, 10),
			Amount: amountRaw, Description: description, Date: date,
			CategoryID: categoryID, Categories: cats, Errors: errs,
		})
		return
	}
	e.ID = id
	if err := a.Expenses.Update(uid(r), &e); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			a.notFound(w, r)
			return
		}
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
func (a *App) ExpenseDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		a.notFound(w, r)
		return
	}
	if err := a.Expenses.Delete(uid(r), id); err != nil && !errors.Is(err, repository.ErrNotFound) {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
