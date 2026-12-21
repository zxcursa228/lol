package repository

import (
	"database/sql"
	"fmt"
	"math"
	"strings"

	"spendtracker/internal/models"
)

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func (r *StatsRepository) ByCategory(userID int64, from, to string) ([]models.CategoryTotal, error) {
	conds := []string{"e.user_id = ?"}
	args := []any{userID}
	if from != "" {
		conds = append(conds, "e.date >= ?")
		args = append(args, from)
	}
	if to != "" {
		conds = append(conds, "e.date <= ?")
		args = append(args, to)
	}

	q := `
SELECT COALESCE(c.name, 'Без категории'), SUM(e.amount)
FROM expenses e
LEFT JOIN categories c ON c.id = e.category_id
WHERE ` + strings.Join(conds, " AND ") + `
GROUP BY e.category_id, c.name
ORDER BY SUM(e.amount) DESC`

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.CategoryTotal{}
	for rows.Next() {
		var t models.CategoryTotal
		if err := rows.Scan(&t.Category, &t.Total); err != nil {
			return nil, err
		}
		t.Total = round2(t.Total)
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *StatsRepository) ByMonth(userID int64, year int) ([]models.MonthTotal, error) {
	from := fmt.Sprintf("%04d-01-01", year)
	to := fmt.Sprintf("%04d-01-01", year+1)

	rows, err := r.db.Query(`
SELECT CAST(substr(date, 6, 2) AS INTEGER) AS m, SUM(amount)
FROM expenses
WHERE user_id = ? AND date >= ? AND date < ?
GROUP BY m`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.MonthTotal, 12)
	for i := range list {
		list[i].Month = i + 1
	}
	for rows.Next() {
		var m int
		var total float64
		if err := rows.Scan(&m, &total); err != nil {
			return nil, err
		}
		if m >= 1 && m <= 12 {
			list[m-1].Total = round2(total)
		}
	}
	return list, rows.Err()
}
