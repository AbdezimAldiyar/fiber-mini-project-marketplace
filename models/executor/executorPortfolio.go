package models

import "time"

type ExecutorPortfolio struct {
	PortfolioID          int       `json:"portfolio_id"`
	ExecutorID           int       `json:"executor_id"`
	PortfolioTitle       string    `json:"portfolio_title"`
	PortfolioType        string    `json:"portfolio_type"`
	PortfolioValue       string    `json:"portfolio_value"`
	PortfolioDescription string    `json:"portfolio_description"`
	CreatedAt            time.Time `json:"created_at"`
}
