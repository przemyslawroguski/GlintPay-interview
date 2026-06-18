package topspenders

import (
	"strings"
	"testing"
	"time"
)

const csvHeader = "First name,Last name,Email,Description,Merchant code,Amount,From Currency,To Currency,Rate,Date\n"

func TestReadTransactions_ParsesValidCardSpendRow(t *testing.T) {
	input := csvHeader +
		"Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,68.5819483,GBP,GBP,1,12/05/2020 08:22\n"

	transactions, err := ReadTransactions(strings.NewReader(input))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(transactions))
	}

	transaction := transactions[0]

	if transaction.FirstName != "Niyah" {
		t.Fatalf("expected first name Niyah, got %s", transaction.FirstName)
	}

	if transaction.LastName != "Singleton" {
		t.Fatalf("expected last name Singleton, got %s", transaction.LastName)
	}

	if transaction.Email != "niyah.singleton@mailinator.com" {
		t.Fatalf("expected email niyah.singleton@mailinator.com, got %s", transaction.Email)
	}

	if transaction.Description != "CARD SPEND" {
		t.Fatalf("expected description CARD SPEND, got %s", transaction.Description)
	}

	if transaction.MerchantCode != "5462" {
		t.Fatalf("expected merchant code 5462, got %s", transaction.MerchantCode)
	}

	if transaction.Amount != 68.5819483 {
		t.Fatalf("expected amount 68.5819483, got %f", transaction.Amount)
	}

	if transaction.FromCurrency != "GBP" {
		t.Fatalf("expected from currency GBP, got %s", transaction.FromCurrency)
	}

	if transaction.ToCurrency != "GBP" {
		t.Fatalf("expected to currency GBP, got %s", transaction.ToCurrency)
	}

	if transaction.Rate != 1 {
		t.Fatalf("expected rate 1, got %f", transaction.Rate)
	}

	expectedDate := time.Date(2020, time.May, 12, 8, 22, 0, 0, time.UTC)

	if !transaction.Date.Equal(expectedDate) {
		t.Fatalf("expected date %v, got %v", expectedDate, transaction.Date)
	}
}

func TestReadTransactions_ParsesRowWithEmptyMerchantCode(t *testing.T) {
	input := csvHeader +
		"Kaelan,Rodriquez,kaelan.rodriquez@mailinator.com,BUY GOLD,,75.5180979,GBP,GGM,47.7555,29/07/2020 17:32\n"

	transactions, err := ReadTransactions(strings.NewReader(input))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(transactions))
	}

	transaction := transactions[0]

	if transaction.MerchantCode != "" {
		t.Fatalf("expected empty merchant code, got %s", transaction.MerchantCode)
	}

	if transaction.Description != "BUY GOLD" {
		t.Fatalf("expected description BUY GOLD, got %s", transaction.Description)
	}
}

func TestReadTransactions_ReturnsErrorForInvalidAmount(t *testing.T) {
	input := csvHeader +
		"Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,INVALID_AMOUNT,GBP,GBP,1,12/05/2020 08:22\n"

	_, err := ReadTransactions(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "parse CSV row 2") {
		t.Fatalf("expected row number in error, got %v", err)
	}

	if !strings.Contains(err.Error(), "invalid amount") {
		t.Fatalf("expected invalid amount error, got %v", err)
	}
}

func TestReadTransactions_ReturnsErrorForInvalidRate(t *testing.T) {
	input := csvHeader +
		"Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,68.5819483,GBP,GBP,INVALID_RATE,12/05/2020 08:22\n"

	_, err := ReadTransactions(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "invalid rate") {
		t.Fatalf("expected invalid rate error, got %v", err)
	}
}

func TestReadTransactions_ReturnsErrorForInvalidDate(t *testing.T) {
	input := csvHeader +
		"Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,68.5819483,GBP,GBP,1,INVALID_DATE\n"

	_, err := ReadTransactions(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "invalid date") {
		t.Fatalf("expected invalid date error, got %v", err)
	}
}
