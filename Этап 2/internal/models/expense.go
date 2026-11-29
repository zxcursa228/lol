// Package models содержит структуры данных приложения.
package models

// Expense — одна трата.
type Expense struct {
	ID          int
	Amount      float64
	Description string
	Date        string // формат YYYY-MM-DD
}
