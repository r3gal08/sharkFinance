package db

import (
	"sharkFinance/backend/models"
	"time"
)

// InsertTransactions inserts a slice of transactions into the database
func (db *DB) InsertTransactions(txs []models.Transaction) error {
	tx, err := db.Conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Parameterize input data
	stmt, err := tx.Prepare(`
		INSERT INTO transactions(date, description, debit, credit, amount, category)
		VALUES(?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, t := range txs {
		dateStr := t.Date.Format(time.DateOnly)
		_, err := stmt.Exec(dateStr, t.Description, t.Debit, t.Credit, t.Amount, t.Category)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetAllTransactions retrieves all transactions sorted by date descending
func (db *DB) GetAllTransactions() ([]models.Transaction, error) {
	rows, err := db.Conn.Query(`
		SELECT id, date, description, debit, credit, amount, category
		FROM transactions
		ORDER BY date DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var dateStr string
		err := rows.Scan(&t.ID, &dateStr, &t.Description, &t.Debit, &t.Credit, &t.Amount, &t.Category)
		if err != nil {
			return nil, err
		}
		
		parsedDate, err := time.Parse(time.DateOnly, dateStr)
		if err == nil {
			t.Date = parsedDate
		}

		txs = append(txs, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return txs, nil
}

// DeleteAllTransactions clears the transactions table (useful before full re-imports)
func (db *DB) DeleteAllTransactions() error {
	_, err := db.Conn.Exec("DELETE FROM transactions")
	return err
}
