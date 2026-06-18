package topspenders

import (
	"fmt"
	"sort"
	"time"
)

const (
	cardSpendDescription = "CARD SPEND"
	monthLayout          = "2006-01"
)

type TopSpender struct {
	Rank           int      `json:"rank"`
	FirstName      string   `json:"first_name"`
	LastName       string   `json:"last_name"`
	Email          string   `json:"email"`
	Month          string   `json:"month"`
	TotalSpendGBP  float64  `json:"total_spend_gbp"`
	CardSpendCount int      `json:"card_spend_count"`
	MerchantCodes  []string `json:"merchant_codes"`
}

type aggregatedSpender struct {
	firstName        string
	lastName         string
	email            string
	totalSpendGBP    float64
	cardSpendCount   int
	merchantCodes    []string
	merchantCodeSeen map[string]bool
}

func FindTopSpenders(transactions []Transaction, month string, limit int) ([]TopSpender, error) {
	if err := validateFindTopSpendersInput(month, limit); err != nil {
		return nil, err
	}

	if limit == 0 {
		return []TopSpender{}, nil
	}

	spendersByEmail := make(map[string]*aggregatedSpender)

	for _, transaction := range transactions {
		if !transactionRelevant(transaction, month) {
			continue
		}

		amountInGBP, err := amountInGBPFrommTransaction(transaction)
		if err != nil {
			continue
		}
		spender, exists := spendersByEmail[transaction.Email]
		if !exists {
			spender = &aggregatedSpender{
				firstName:        transaction.FirstName,
				lastName:         transaction.LastName,
				email:            transaction.Email,
				merchantCodes:    make([]string, 0),
				merchantCodeSeen: make(map[string]bool),
			}

			spendersByEmail[transaction.Email] = spender
		}

		spender.totalSpendGBP += amountInGBP
		spender.cardSpendCount++

		if transaction.MerchantCode != "" && !spender.merchantCodeSeen[transaction.MerchantCode] {
			spender.merchantCodeSeen[transaction.MerchantCode] = true
			spender.merchantCodes = append(spender.merchantCodes, transaction.MerchantCode)
		}
	}

	result := make([]TopSpender, 0, len(spendersByEmail))

	for _, spender := range spendersByEmail {
		result = append(result, TopSpender{
			FirstName:      spender.firstName,
			LastName:       spender.lastName,
			Email:          spender.email,
			Month:          month,
			TotalSpendGBP:  spender.totalSpendGBP,
			CardSpendCount: spender.cardSpendCount,
			MerchantCodes:  spender.merchantCodes,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].TotalSpendGBP == result[j].TotalSpendGBP {
			return result[i].Email < result[j].Email
		}

		return result[i].TotalSpendGBP > result[j].TotalSpendGBP
	})

	if limit > len(result) {
		limit = len(result)
	}

	result = result[:limit]

	for i := range result {
		result[i].Rank = i + 1
	}

	return result, nil
}

func amountInGBPFrommTransaction(transaction Transaction) (float64, error) {
	if transaction.FromCurrency == "GBP" {
		return transaction.Amount, nil
	}
	if transaction.FromCurrency == "GGM" && transaction.ToCurrency == "GBP" {
		return transaction.Amount * transaction.Rate, nil
	}

	return 0, fmt.Errorf(
		"unsupported currency conversion: %s to %s",
		transaction.FromCurrency,
		transaction.ToCurrency,
	)
}

func transactionRelevant(transaction Transaction, month string) bool {
	if transaction.Description != cardSpendDescription {
		return false
	}
	if transaction.Date.Format(monthLayout) != month {
		return false
	}

	return true
}

func validateFindTopSpendersInput(month string, limit int) error {
	if _, err := time.Parse(monthLayout, month); err != nil {
		return fmt.Errorf("invalid month %q: expected format YYYY-MM", month)
	}

	if limit < 0 {
		return fmt.Errorf("limit must not be negative")
	}

	return nil
}
