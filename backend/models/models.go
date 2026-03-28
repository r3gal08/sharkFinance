package models

import "time"

// Transaction represents a single row from the CIBC CSV
type Transaction struct {
	ID          int64     `json:"id"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Debit       *float64  `json:"debit"`
	Credit      *float64  `json:"credit"`
	Amount      float64   `json:"amount"` 
	Category    string    `json:"category"`
}
