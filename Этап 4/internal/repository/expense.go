// Package repository инкапсулирует весь SQL-код приложения.
// Обработчики HTTP SQL не пишут — они только вызывают методы репозитория.
package repository

import (
	"database/sql"
	"errors"
	"strings"

	"spendtracker/internal/models"
)

// ErrNotFound возвращается, когда записи с таким id нет.
var ErrNotFound = errors.New("repository: запись не найдена")

// ExpenseFilter — необязательные условия выборки.
// Нулевое значение поля означает «этот фильтр не задан».
type ExpenseFilter struct {
	CategoryID int64  // 0 — любая категория
	From, To   string // YYYY-MM-DD; пустая строка — без ограничения
}

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Общая часть SELECT. JOIN подтягивает название категории в том же запросе,
// поэтому на каждую трату не нужен отдельный запрос (нет проблемы N+1).
// LEFT JOIN (а не INNER) сохраняет траты без категории — у них c.name будет NULL,
// а COALESCE подставит текст по умолчанию.
const expenseSelect = `
SELECT e.id,
       COALESCE(e.category_id, 0),
       COALESCE(c.name, 'Без категории'),
       e.amount, e.description, e.date
FROM expenses e
LEFT JOIN categories c ON c.id = e.category_id`

type scanner interface {
	Scan(dest ...any) error
}

func scanExpense(s scanner) (models.Expense, error) {
	var e models.Expense
	err := s.Scan(&e.ID, &e.CategoryID, &e.CategoryName, &e.Amount, &e.Description, &e.Date)
	return e, err
}

// nullableCategory превращает 0 в NULL для записи в базу.
func nullableCategory(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// Create добавляет трату и записывает присвоенный базой id в e.ID.
func (r *ExpenseRepository) Create(e *models.Expense) error {
	res, err := r.db.Exec(
		`INSERT INTO expenses (category_id, amount, description, date) VALUES (?, ?, ?, ?)`,
		nullableCategory(e.CategoryID), e.Amount, e.Description, e.Date)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

// GetAll возвращает траты с учётом фильтров. Условия WHERE добавляются
// динамически — только те, которые пользователь действительно задал.
// Сами значения всегда уходят через плейсхолдеры ?, в строку SQL попадают
// только наши собственные фиксированные фрагменты условий.
func (r *ExpenseRepository) GetAll(f ExpenseFilter) ([]models.Expense, error) {
	var (
		conds []string
		args  []any
	)
	if f.CategoryID > 0 {
		conds = append(conds, "e.category_id = ?")
		args = append(args, f.CategoryID)
	}
	if f.From != "" {
		conds = append(conds, "e.date >= ?")
		args = append(args, f.From)
	}
	if f.To != "" {
		conds = append(conds, "e.date <= ?")
		args = append(args, f.To)
	}

	q := expenseSelect
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	q += " ORDER BY e.date DESC, e.id DESC"

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Expense
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

// GetByID возвращает одну трату или ErrNotFound.
func (r *ExpenseRepository) GetByID(id int64) (models.Expense, error) {
	e, err := scanExpense(r.db.QueryRow(expenseSelect+` WHERE e.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

// Update меняет категорию, сумму, описание и дату. Если записи нет — ErrNotFound.
func (r *ExpenseRepository) Update(e *models.Expense) error {
	res, err := r.db.Exec(
		`UPDATE expenses SET category_id = ?, amount = ?, description = ?, date = ? WHERE id = ?`,
		nullableCategory(e.CategoryID), e.Amount, e.Description, e.Date, e.ID)
	return checkAffected(res, err)
}

// Delete удаляет трату. Если записи нет — ErrNotFound.
func (r *ExpenseRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM expenses WHERE id = ?`, id)
	return checkAffected(res, err)
}

func checkAffected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
