package topspenders

import (
	"math"
	"testing"
	"time"
)

func TestFindTopSpenders_ReturnsEmptyResult_WhenNoTransactions(t *testing.T) {
	result, err := FindTopSpenders(nil, "2020-05", 5)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("expected empty result, got %d spenders", len(result))
	}
}

func TestFindTopSpenders_FiltersByCardSpendAndMonth(t *testing.T) {
	transactions := []Transaction{
		{
			FirstName:    "Niyah",
			LastName:     "Singleton",
			Email:        "niyah.singleton@mailinator.com",
			Description:  "CARD SPEND",
			MerchantCode: "5462",
			Amount:       68.58,
			FromCurrency: "GBP",
			ToCurrency:   "GBP",
			Rate:         1,
			Date:         mustDate(t, "12/05/2020 08:22"),
		},
		{
			FirstName:    "June",
			LastName:     "User",
			Email:        "june.user@mailinator.com",
			Description:  "CARD SPEND",
			MerchantCode: "5411",
			Amount:       999,
			FromCurrency: "GBP",
			ToCurrency:   "GBP",
			Rate:         1,
			Date:         mustDate(t, "12/06/2020 08:22"),
		},
		{
			FirstName:    "Gold",
			LastName:     "Buyer",
			Email:        "gold.buyer@mailinator.com",
			Description:  "BUY GOLD",
			Amount:       999,
			FromCurrency: "GBP",
			ToCurrency:   "GGM",
			Rate:         50,
			Date:         mustDate(t, "12/05/2020 08:22"),
		},
	}

	result, err := FindTopSpenders(transactions, "2020-05", 5)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 spender, got %d", len(result))
	}

	if result[0].Email != "niyah.singleton@mailinator.com" {
		t.Fatalf("expected Niyah, got %s", result[0].Email)
	}

	assertFloatEquals(t, 68.58, result[0].TotalSpendGBP)
}

func TestFindTopSpenders_AggregatesTransactionsByEmail(t *testing.T) {
	transactions := []Transaction{
		{
			FirstName:    "Eryn",
			LastName:     "Ortega",
			Email:        "eryn.ortega@mailinator.com",
			Description:  "CARD SPEND",
			MerchantCode: "5072",
			Amount:       10,
			FromCurrency: "GBP",
			ToCurrency:   "GBP",
			Rate:         1,
			Date:         mustDate(t, "12/05/2020 08:22"),
		},
		{
			FirstName:    "Eryn",
			LastName:     "Ortega",
			Email:        "eryn.ortega@mailinator.com",
			Description:  "CARD SPEND",
			MerchantCode: "5411",
			Amount:       2,
			FromCurrency: "GGM",
			ToCurrency:   "GBP",
			Rate:         50,
			Date:         mustDate(t, "13/05/2020 08:22"),
		},
	}

	result, err := FindTopSpenders(transactions, "2020-05", 5)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 spender, got %d", len(result))
	}

	spender := result[0]

	assertFloatEquals(t, 110, spender.TotalSpendGBP)

	if spender.CardSpendCount != 2 {
		t.Fatalf("expected card spend count 2, got %d", spender.CardSpendCount)
	}

	if len(spender.MerchantCodes) != 2 {
		t.Fatalf("expected 2 merchant codes, got %d", len(spender.MerchantCodes))
	}
}

func TestFindTopSpenders_SortsByTotalSpendAndAppliesLimit(t *testing.T) {
	transactions := []Transaction{
		cardSpend("low@mailinator.com", "Low", "User", 10),
		cardSpend("high@mailinator.com", "High", "User", 100),
		cardSpend("middle@mailinator.com", "Middle", "User", 50),
	}

	result, err := FindTopSpenders(transactions, "2020-05", 2)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 spenders, got %d", len(result))
	}

	if result[0].Email != "high@mailinator.com" {
		t.Fatalf("expected high spender first, got %s", result[0].Email)
	}

	if result[1].Email != "middle@mailinator.com" {
		t.Fatalf("expected middle spender second, got %s", result[1].Email)
	}

	if result[0].Rank != 1 {
		t.Fatalf("expected first rank to be 1, got %d", result[0].Rank)
	}

	if result[1].Rank != 2 {
		t.Fatalf("expected second rank to be 2, got %d", result[1].Rank)
	}
}

func cardSpend(email string, firstName string, lastName string, amount float64) Transaction {
	return Transaction{
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Description:  "CARD SPEND",
		MerchantCode: "5411",
		Amount:       amount,
		FromCurrency: "GBP",
		ToCurrency:   "GBP",
		Rate:         1,
		Date:         time.Date(2020, time.May, 12, 8, 22, 0, 0, time.UTC),
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()

	date, err := time.Parse("02/01/2006 15:04", value)
	if err != nil {
		t.Fatalf("failed to parse test date: %v", err)
	}

	return date
}

func assertFloatEquals(t *testing.T, expected float64, actual float64) {
	t.Helper()

	const tolerance = 0.0001

	if math.Abs(expected-actual) > tolerance {
		t.Fatalf("expected %f, got %f", expected, actual)
	}
}
