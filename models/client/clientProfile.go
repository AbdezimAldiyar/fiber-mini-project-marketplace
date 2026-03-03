package models

import "time"

type ClientProfile struct {
	ClientProfileID     int        `json:"client_profile_id"`
	ClientID            int        `json:"client_id"`
	ClientStatus        string     `json:"client_status"`
	ClientVerified      bool       `json:"client_verified"`
	ClientCancelledReqs int        `json:"client_cancelled_requests"`
	ClientArchivedDeals int        `json:"client_archived_deals"`
	ClientLastDealAt    *time.Time `json:"client_last_deal_at"`
	ClientCountry       *string    `json:"client_country"`
	ClientCompanyName   *string    `json:"client_company_name"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}
