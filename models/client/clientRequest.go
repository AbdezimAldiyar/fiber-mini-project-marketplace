package models

import "time"

type ClientRequest struct {
	RequestID   int       `json:"request_id"`
	ClientID    int       `json:"client_id"`
	CategoryID  int       `json:"category_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Budget      float64   `json:"budget"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
