package models

import "time"

type ExecutorOffer struct {
	OfferID    int64 `json:"offer_id"`
	RequestID  int64 `json:"request_id"`
	ExecutorID int64 `json:"executor_id"`

	OfferPrice float64 `json:"offer_price"`
	Comment    string  `json:"comment"`
	Status     string  `json:"status"`

	CreatedAt time.Time `json:"created_at"`
}
