package models

import "time"

type ClientFinances struct {
	FinanceID     int       `json:"finance_id"`
	ClientID      int       `json:"client_id"`
	Balance       float64   `json:"balance"`
	TotalPaid     float64   `json:"total_paid"`
	TotalRefunded float64   `json:"total_refunded"`
	Currency      string    `json:"currency"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	BankName  string `json:"bank_name"`
	CardBrand string `json:"card_brand"`
	CardLast4 string `json:"card_last4"`

	PaymentToken string `json:"-"` // не светим наружу
}

type ClientFinancesFilters struct {
	ClientID   *int
	Currency   string
	MinBalance *float64
	MaxBalance *float64
	MinPaid    *float64
	MaxPaid    *float64
	MinRefund  *float64
	MaxRefund  *float64
}
