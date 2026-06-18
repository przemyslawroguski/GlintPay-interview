package topspenders

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "02/01/2006 15:04"

func ReadTransactionsFromFile(path string) ([]Transaction, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open CSV file: %w", err)
	}
	defer file.Close()

	return ReadTransactions(file)
}

func ReadTransactions(reader io.Reader) ([]Transaction, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	_, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	var transactions []Transaction
	rowNumber := 1

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}

		rowNumber++

		if err != nil {
			return nil, fmt.Errorf("read CSV row %d: %w", rowNumber, err)
		}

		transaction, err := parseTransaction(row)
		if err != nil {
			return nil, fmt.Errorf("parse CSV row %d: %w", rowNumber, err)
		}

		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func parseTransaction(row []string) (Transaction, error) {
	if len(row) != 10 {
		return Transaction{}, fmt.Errorf("expected 10 columns, got %d", len(row))
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(row[5]), 64)
	if err != nil {
		return Transaction{}, fmt.Errorf("invalid amount %q: %w", row[5], err)
	}

	rate, err := strconv.ParseFloat(strings.TrimSpace(row[8]), 64)
	if err != nil {
		return Transaction{}, fmt.Errorf("invalid rate %q: %w", row[8], err)
	}

	date, err := time.Parse(dateLayout, strings.TrimSpace(row[9]))
	if err != nil {
		return Transaction{}, fmt.Errorf("invalid date %q: %w", row[9], err)
	}

	return Transaction{
		FirstName:    strings.TrimSpace(row[0]),
		LastName:     strings.TrimSpace(row[1]),
		Email:        strings.TrimSpace(row[2]),
		Description:  strings.TrimSpace(row[3]),
		MerchantCode: strings.TrimSpace(row[4]),
		Amount:       amount,
		FromCurrency: strings.TrimSpace(row[6]),
		ToCurrency:   strings.TrimSpace(row[7]),
		Rate:         rate,
		Date:         date,
	}, nil
}
