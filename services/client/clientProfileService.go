package client

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	clientModels "marketplace_of_services/models/client"
)

var (
	ErrClientProfileNotFound = errors.New("client profile not found")
	ErrClientHasRelations    = errors.New("client has related records")
)

// ----------------- GET -----------------

func GetClientProfileByID(profileID int) (clientModels.ClientProfile, error) {
	var it clientModels.ClientProfile

	q := `
		SELECT client_profile_id, client_id, client_status, client_verified,
		       client_cancelled_requests, client_archived_deals, client_last_deal_at,
		       client_country, client_company_name, created_at, updated_at
		FROM client_profile
		WHERE client_profile_id = $1
	`

	err := database.DB.QueryRow(q, profileID).Scan(
		&it.ClientProfileID,
		&it.ClientID,
		&it.ClientStatus,
		&it.ClientVerified,
		&it.ClientCancelledReqs,
		&it.ClientArchivedDeals,
		&it.ClientLastDealAt,
		&it.ClientCountry,
		&it.ClientCompanyName,
		&it.CreatedAt,
		&it.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientProfile{}, ErrClientProfileNotFound
	}
	if err != nil {
		return clientModels.ClientProfile{}, err
	}
	return it, nil
}

// ----------------- GET -----------------

func GetClientProfileByClientID(clientID int) (clientModels.ClientProfile, error) {
	var it clientModels.ClientProfile

	q := `
		SELECT client_profile_id, client_id, client_status, client_verified,
		       client_cancelled_requests, client_archived_deals, client_last_deal_at,
		       client_country, client_company_name, created_at, updated_at
		FROM client_profile
		WHERE client_id = $1
	`

	err := database.DB.QueryRow(q, clientID).Scan(
		&it.ClientProfileID,
		&it.ClientID,
		&it.ClientStatus,
		&it.ClientVerified,
		&it.ClientCancelledReqs,
		&it.ClientArchivedDeals,
		&it.ClientLastDealAt,
		&it.ClientCountry,
		&it.ClientCompanyName,
		&it.CreatedAt,
		&it.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientProfile{}, ErrClientProfileNotFound
	}
	if err != nil {
		return clientModels.ClientProfile{}, err
	}
	return it, nil
}

// ----------------- GET -----------------

func GetAllClientProfiles(page, limit int) ([]clientModels.ClientProfile, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM client_profile`).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := `
		SELECT client_profile_id, client_id, client_status, client_verified,
		       client_cancelled_requests, client_archived_deals, client_last_deal_at,
		       client_country, client_company_name, created_at, updated_at
		FROM client_profile
		ORDER BY client_profile_id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := database.DB.Query(q, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]clientModels.ClientProfile, 0, limit)
	for rows.Next() {
		var it clientModels.ClientProfile
		if err := rows.Scan(
			&it.ClientProfileID,
			&it.ClientID,
			&it.ClientStatus,
			&it.ClientVerified,
			&it.ClientCancelledReqs,
			&it.ClientArchivedDeals,
			&it.ClientLastDealAt,
			&it.ClientCountry,
			&it.ClientCompanyName,
			&it.CreatedAt,
			&it.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- POST -----------------

func CreateClientProfile(payload clientModels.ClientProfile) (clientModels.ClientProfile, error) {

	if payload.ClientID <= 0 {
		return clientModels.ClientProfile{}, errors.New("client_id required")
	}

	// статус регулирует система
	status := "active"

	query := `
		INSERT INTO client_profile
		(client_id, client_status, client_verified,
		 client_cancelled_requests, client_archived_deals,
		 client_country, client_company_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING client_profile_id, client_id, client_status, client_verified,
		          client_cancelled_requests, client_archived_deals,
		          client_last_deal_at, client_country,
		          client_company_name, created_at, updated_at
	`

	var created clientModels.ClientProfile

	err := database.DB.QueryRow(
		query,
		payload.ClientID,
		status, // всегда active
		false,  // verified всегда false
		0,
		0,
		payload.ClientCountry,
		payload.ClientCompanyName,
	).Scan(
		&created.ClientProfileID,
		&created.ClientID,
		&created.ClientStatus,
		&created.ClientVerified,
		&created.ClientCancelledReqs,
		&created.ClientArchivedDeals,
		&created.ClientLastDealAt,
		&created.ClientCountry,
		&created.ClientCompanyName,
		&created.CreatedAt,
		&created.UpdatedAt,
	)

	if err != nil {
		return clientModels.ClientProfile{}, err
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateClientProfileFull(profileID int, payload clientModels.ClientProfile) (clientModels.ClientProfile, error) {

	current, err := GetClientProfileByID(profileID)
	if err != nil {
		return clientModels.ClientProfile{}, err
	}

	payload.ClientStatus = strings.TrimSpace(payload.ClientStatus)
	if payload.ClientStatus == "" {
		payload.ClientStatus = current.ClientStatus
	}

	if payload.ClientCountry != nil {
		trimmed := strings.TrimSpace(*payload.ClientCountry)
		payload.ClientCountry = &trimmed
	}

	if payload.ClientCompanyName != nil {
		trimmed := strings.TrimSpace(*payload.ClientCompanyName)
		payload.ClientCompanyName = &trimmed
	}

	q := `
		UPDATE client_profile
		SET client_status = $1,
		    client_verified = $2,
		    client_country = $3,
		    client_company_name = $4,
		    updated_at = NOW()
		WHERE client_profile_id = $5
		RETURNING client_profile_id, client_id, client_status, client_verified,
		          client_cancelled_requests, client_archived_deals, client_last_deal_at,
		          client_country, client_company_name, created_at, updated_at
	`

	var saved clientModels.ClientProfile
	err = database.DB.QueryRow(
		q,
		payload.ClientStatus,
		payload.ClientVerified,
		payload.ClientCountry,
		payload.ClientCompanyName,
		profileID,
	).Scan(
		&saved.ClientProfileID,
		&saved.ClientID,
		&saved.ClientStatus,
		&saved.ClientVerified,
		&saved.ClientCancelledReqs,
		&saved.ClientArchivedDeals,
		&saved.ClientLastDealAt,
		&saved.ClientCountry,
		&saved.ClientCompanyName,
		&saved.CreatedAt,
		&saved.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientProfile{}, ErrClientProfileNotFound
	}
	if err != nil {
		return clientModels.ClientProfile{}, err
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateClientProfile(profileID int, patch map[string]any) (clientModels.ClientProfile, error) {
	current, err := GetClientProfileByID(profileID)
	if err != nil {
		return clientModels.ClientProfile{}, err
	}

	// запрет менять статистику и системные поля
	forbidden := map[string]bool{
		"client_profile_id":         true,
		"client_id":                 true,
		"created_at":                true,
		"updated_at":                true,
		"client_cancelled_requests": true,
		"client_archived_deals":     true,
		"client_last_deal_at":       true,
	}
	for k := range patch {
		if forbidden[k] {
			return clientModels.ClientProfile{}, errors.New(k + " cannot be changed")
		}
	}

	if v, ok := patch["client_status"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientProfile{}, errors.New("client_status must be string")
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return clientModels.ClientProfile{}, errors.New("client_status cannot be empty")
		}
		current.ClientStatus = s
	}

	if v, ok := patch["client_verified"]; ok {
		b, ok := v.(bool)
		if !ok {
			return clientModels.ClientProfile{}, errors.New("client_verified must be boolean")
		}
		current.ClientVerified = b
	}

	if v, ok := patch["client_country"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientProfile{}, errors.New("client_country must be string")
		}

		s = strings.TrimSpace(s)

		if s == "" {
			current.ClientCountry = nil
		} else {
			current.ClientCountry = &s
		}
	}

	if v, ok := patch["client_company_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientProfile{}, errors.New("client_company_name must be string")
		}

		s = strings.TrimSpace(s)

		if s == "" {
			current.ClientCompanyName = nil
		} else {
			current.ClientCompanyName = &s
		}
	}
	return UpdateClientProfileFull(profileID, current)
}

// ----------------- DELETE -----------------

func DeleteClientProfile(profileID int) error {

	//существует ли профиль и получаем client_id
	var clientID int
	err := database.DB.QueryRow(
		`SELECT client_id FROM client_profile WHERE client_profile_id = $1`,
		profileID,
	).Scan(&clientID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrClientProfileNotFound
	}
	if err != nil {
		return err
	}

	//есть ли заявки клиента
	var requestsCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_requests WHERE client_id = $1`,
		clientID,
	).Scan(&requestsCnt); err != nil {
		return err
	}
	if requestsCnt > 0 {
		return ErrClientHasRelations
	}

	//есть ли финансы
	var financesCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_finances WHERE client_id = $1`,
		clientID,
	).Scan(&financesCnt); err == nil {
		if financesCnt > 0 {
			return ErrClientHasRelations
		}
	}

	//есть ли сделки
	var dealsCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM deals WHERE client_id = $1`,
		clientID,
	).Scan(&dealsCnt); err == nil {
		if dealsCnt > 0 {
			return ErrClientHasRelations
		}
	}

	// удаляем профиль
	res, err := database.DB.Exec(
		`DELETE FROM client_profile WHERE client_profile_id = $1`,
		profileID,
	)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return ErrClientProfileNotFound
	}

	return nil
}
