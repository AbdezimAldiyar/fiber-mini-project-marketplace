package models

import "time"

type ExecutorFinances struct {
	FinancesID     int       `json:"finances_id"`
	ExecutorID     int       `json:"executor_id"`
	Balance        float64   `json:"balance"`
	TotalEarned    float64   `json:"total_earned"`
	TotalWithdrawn float64   `json:"total_withdrawn"`
	Currency       string    `json:"currency"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	BankName  string `json:"bank_name"`
	CardBrand string `json:"card_brand"`
	CardLast4 string `json:"card_last4"`

	PaymentToken string `json:"-"` // не светим наружу
}

type ExecutorFinancesFilters struct {
	ExecutorID *int
	Currency   string

	MinBalance *float64
	MaxBalance *float64

	MinEarned *float64
	MaxEarned *float64

	MinWithdrawn *float64
	MaxWithdrawn *float64
}
