package models

import "time"

type Client struct {
	ClientID        int       `json:"client_id"`
	ClientName      string    `json:"client_name"`
	Email           string    `json:"email"`
	ClientPassword  string    `json:"client_password"`
	CreatedAt       time.Time `json:"created_at"`
	CreatedRequests int       `json:"created_requests"`
	ClientRating    float64   `json:"client_rating"`
}
