package models

import "time"

type Executor struct {
	ExecutorID       int       `json:"executor_id" db:"executor_id"`
	ExecutorName     string    `json:"executor_name" db:"executor_name"`
	Email            string    `json:"email" db:"email"`
	ExecutorPassword string    `json:"executor_password" db:"executor_password"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	Rating           float64   `json:"rating" db:"rating"`
	CompletedOrders  int       `json:"completed_orders" db:"completed_orders"`
}
