package main

import (
	"context"
	"fmt"
	"sharkFinance/backend/db"
	"sharkFinance/backend/models"
	"sharkFinance/backend/parser"
)

// App struct
type App struct {
	ctx context.Context
	db  *db.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	database, err := db.New("sharkfinance.db")
	if err != nil {
		fmt.Println("Failed to initialize database:", err)
		return
	}
	a.db = database
}

// ImportCSV parses a CIBC CSV file and saves the transactions to the database
func (a *App) ImportCSV(filePath string) (string, error) {
	if a.db == nil {
		return "", fmt.Errorf("database not initialized")
	}

	transactions, err := parser.ParseCIBC(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to parse CSV: %w", err)
	}

	// Clear old transactions before importing to avoid duplicates
	if err := a.db.DeleteAllTransactions(); err != nil {
		return "", fmt.Errorf("failed to clear old transactions: %w", err)
	}

	err = a.db.InsertTransactions(transactions)
	if err != nil {
		return "", fmt.Errorf("failed to save transactions: %w", err)
	}

	return fmt.Sprintf("Successfully imported %d transactions", len(transactions)), nil
}

// shutdown is called at application termination
func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		a.db.Close()
	}
}

// GetTransactions retrieves all transactions from the database
func (a *App) GetTransactions() ([]models.Transaction, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	return a.db.GetAllTransactions()
}
