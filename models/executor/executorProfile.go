package models

import "time"

type ExecutorProfile struct {
	ProfileID               int       `json:"profile_id" db:"profile_id"`
	ExecutorID              int       `json:"executor_id" db:"executor_id"`
	ExecutorStatus          string    `json:"executor_status" db:"executor_status"`
	ExecutorVerified        bool      `json:"executor_verified" db:"executor_verified"`
	ExecutorExperienceYears int       `json:"executor_experience_years" db:"executor_experience_years"`
	ExecutorCountry         *string   `json:"executor_country" db:"executor_country"`
	ExecutorCompanyName     *string   `json:"executor_company_name" db:"executor_company_name"`
	MainPortfolioID         *int      `json:"main_portfolio_id" db:"main_portfolio_id"`
	CreatedAt               time.Time `json:"created_at" db:"created_at"`
	UpdatedAt               time.Time `json:"updated_at" db:"updated_at"`
}
