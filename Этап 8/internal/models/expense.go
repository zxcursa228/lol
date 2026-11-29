package models
type Category struct {
	ID   int64
	Name string
}

type Expense struct {
	ID           int64
	CategoryID   int64  
	CategoryName string 
	Amount       float64
	Description  string
	Date         string 
}
