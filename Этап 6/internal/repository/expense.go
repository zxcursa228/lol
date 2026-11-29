package repository

import (
	"database/sql"
	"errors"
	"strings"

	"spendtracker/internal/models"
)

var ErrNotFound = errors.New("repository: запись не найдена")

type ExpenseFilter struct {
	UserID     int64 
	CategoryID int64  
	From, To   string  
}

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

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

func nullableCategory(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

func (r *ExpenseRepository) Create(userID int64, e *models.Expense) error {
	res, err := r.db.Exec(
		`INSERT INTO expenses (user_id, category_id, amount, description, date) VALUES (?, ?, ?, ?, ?)`,
		userID, nullableCategory(e.CategoryID), e.Amount, e.Description, e.Date)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

func (r *ExpenseRepository) GetAll(f ExpenseFilter) ([]models.Expense, error) {
	conds := []string{"e.user_id = ?"}
	args := []any{f.UserID}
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

	q := expenseSelect + " WHERE " + strings.Join(conds, " AND ")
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

func (r *ExpenseRepository) GetByID(userID, id int64) (models.Expense, error) {
	e, err := scanExpense(r.db.QueryRow(expenseSelect+` WHERE e.id = ? AND e.user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

func (r *ExpenseRepository) Update(userID int64, e *models.Expense) error {
	res, err := r.db.Exec(
		`UPDATE expenses SET category_id = ?, amount = ?, description = ?, date = ? WHERE id = ? AND user_id = ?`,
		nullableCategory(e.CategoryID), e.Amount, e.Description, e.Date, e.ID, userID)
	return checkAffected(res, err)
}

func (r *ExpenseRepository) Delete(userID, id int64) error {
	res, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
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
