package topspenders

import "time"

type Transaction struct {
	FirstName    string
	LastName     string
	Email        string
	Description  string
	MerchantCode string
	Amount       float64
	FromCurrency string
	ToCurrency   string
	Rate         float64
	Date         time.Time
}
