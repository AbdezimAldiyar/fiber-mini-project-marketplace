package models

import "time"

type Category struct {
	CategoryID       int64     `json:"category_id"`
	CategoryName     string    `json:"category_name"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	ParentCategoryID *int64    `json:"parent_category_id,omitempty"`
}
