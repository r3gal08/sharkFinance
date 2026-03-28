package parser

import (
	"encoding/csv"
	"os"
	"sharkFinance/backend/models"
	"strconv"
	"strings"
	"time"
)

// ParseCIBC reads a CIBC CSV file and converts it into a slice of Transactions
func ParseCIBC(filePath string) ([]models.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Read the header
	if _, err := reader.Read(); err != nil {
		return nil, err
	}

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var transactions []models.Transaction

	for _, record := range records {
		if len(record) < 4 {
			continue // skip empty lines or invalid rows
		}

		dateStr := strings.TrimSpace(record[0])
		desc := strings.TrimSpace(record[1])
		debitStr := strings.TrimSpace(record[2])
		creditStr := strings.TrimSpace(record[3])

		// Parse Date
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue // skip rows without valid dates
		}

		// Parse Amounts
		var debit *float64
		var credit *float64
		var amount float64

		if debitStr != "" {
			if val, err := strconv.ParseFloat(debitStr, 64); err == nil {
				debit = &val
				amount = -val
			}
		}

		if creditStr != "" {
			if val, err := strconv.ParseFloat(creditStr, 64); err == nil {
				credit = &val
				amount = val
			}
		}

		// Simple Auto-Categorization (can be expanded later, or sent to LLM)
		category := categorize(desc)

		t := models.Transaction{
			Date:        date,
			Description: desc,
			Debit:       debit,
			Credit:      credit,
			Amount:      amount,
			Category:    category,
		}

		transactions = append(transactions, t)
	}

	return transactions, nil
}

// TODO: Hhahahahahaha
// Create some heuristics/LLM/ anything else would be good here
// categorize attempts to assign a category based on keywords
func categorize(desc string) string {
	d := strings.ToUpper(desc)
	switch {
	case strings.Contains(d, "SOBEYS"), strings.Contains(d, "SUPERSTORE"), strings.Contains(d, "WAL-MART"):
		return "Groceries"
	case strings.Contains(d, "TIM HORTONS"), strings.Contains(d, "MCDONALD'S"), strings.Contains(d, "CREATIVE CUP"):
		return "Dining & Coffee"
	case strings.Contains(d, "NSLC"), strings.Contains(d, "BREWING"), strings.Contains(d, "PUB"), strings.Contains(d, "LOUNGE"):
		return "Entertainment/Alcohol"
	case strings.Contains(d, "PETRO-CANADA"), strings.Contains(d, "IRVING"), strings.Contains(d, "ULTRAMAR"):
		return "Gas/Transport"
	case strings.Contains(d, "AMAZON"):
		return "Shopping"
	case strings.Contains(d, "EASTLINK"), strings.Contains(d, "Spotify"):
		return "Subscriptions"
	case strings.Contains(d, "PAYMENT THANK YOU"):
		return "Credit Card Payment"
	default:
		return "Uncategorized"
	}
}
