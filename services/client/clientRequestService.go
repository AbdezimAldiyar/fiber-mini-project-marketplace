package client

import (
	"database/sql"
	"errors"
	"marketplace_of_services/database"
	clientModels "marketplace_of_services/models/client"
	"strings"
)

// ----------------- GET -----------------

func GetAllClientRequests(limit, offset int) ([]clientModels.ClientRequest, error) {

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	query := `
		SELECT request_id, client_id, category_id,
		       title, description, budget,
		       status, created_at
		FROM client_requests
		ORDER BY request_id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := database.DB.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []clientModels.ClientRequest

	for rows.Next() {
		var r clientModels.ClientRequest

		err := rows.Scan(
			&r.RequestID,
			&r.ClientID,
			&r.CategoryID,
			&r.Title,
			&r.Description,
			&r.Budget,
			&r.Status,
			&r.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		list = append(list, r)
	}

	return list, nil
}

// ----------------- GET -----------------

func GetClientRequestByID(id int) (clientModels.ClientRequest, error) {

	query := `
		SELECT request_id, client_id, category_id,
		       title, description, budget,
		       status, created_at
		FROM client_requests
		WHERE request_id = $1
	`

	var r clientModels.ClientRequest

	err := database.DB.QueryRow(query, id).Scan(
		&r.RequestID,
		&r.ClientID,
		&r.CategoryID,
		&r.Title,
		&r.Description,
		&r.Budget,
		&r.Status,
		&r.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientRequest{}, errors.New("not found")
	}
	if err != nil {
		return clientModels.ClientRequest{}, err
	}

	return r, nil
}

// ----------------- POST -----------------

func CreateClientRequest(payload clientModels.ClientRequest) (clientModels.ClientRequest, error) {

	if payload.ClientID <= 0 || payload.CategoryID <= 0 {
		return clientModels.ClientRequest{}, errors.New("client_id and category_id required")
	}

	payload.Title = strings.TrimSpace(payload.Title)
	if payload.Title == "" {
		return clientModels.ClientRequest{}, errors.New("title required")
	}

	status := "open"

	query := `
		INSERT INTO client_requests
		(client_id, category_id, title, description, budget, status)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING request_id, client_id, category_id,
		          title, description, budget,
		          status, created_at
	`

	var created clientModels.ClientRequest

	err := database.DB.QueryRow(
		query,
		payload.ClientID,
		payload.CategoryID,
		payload.Title,
		payload.Description,
		payload.Budget,
		status,
	).Scan(
		&created.RequestID,
		&created.ClientID,
		&created.CategoryID,
		&created.Title,
		&created.Description,
		&created.Budget,
		&created.Status,
		&created.CreatedAt,
	)

	if err != nil {
		return clientModels.ClientRequest{}, err
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateClientRequestFull(requestID int, payload clientModels.ClientRequest) (clientModels.ClientRequest, error) {
	if requestID <= 0 {
		return clientModels.ClientRequest{}, errors.New("request_id must be > 0")
	}

	title := strings.TrimSpace(payload.Title)
	desc := strings.TrimSpace(payload.Description)

	if title == "" {
		return clientModels.ClientRequest{}, errors.New("title is required")
	}
	if desc == "" {
		return clientModels.ClientRequest{}, errors.New("description is required")
	}
	if payload.Budget <= 0 {
		return clientModels.ClientRequest{}, errors.New("budget must be > 0")
	}

	q := `
		UPDATE client_requests
		SET title = $1,
		    description = $2,
		    budget = $3
		WHERE request_id = $4
		RETURNING request_id, client_id, category_id, title, description, budget, status, created_at
	`

	var saved clientModels.ClientRequest
	err := database.DB.QueryRow(q, title, desc, payload.Budget, requestID).Scan(
		&saved.RequestID,
		&saved.ClientID,
		&saved.CategoryID,
		&saved.Title,
		&saved.Description,
		&saved.Budget,
		&saved.Status,
		&saved.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientRequest{}, errors.New("not found")
	}
	if err != nil {
		return clientModels.ClientRequest{}, err
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateClientRequest(id int, patch map[string]any) (clientModels.ClientRequest, error) {

	current, err := GetClientRequestByID(id)
	if err != nil {
		return clientModels.ClientRequest{}, err
	}

	if v, ok := patch["title"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientRequest{}, errors.New("title must be string")
		}
		current.Title = strings.TrimSpace(s)
	}

	if v, ok := patch["description"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientRequest{}, errors.New("description must be string")
		}
		current.Description = s
	}

	if v, ok := patch["budget"]; ok {
		f, ok := v.(float64)
		if !ok {
			return clientModels.ClientRequest{}, errors.New("budget must be number")
		}
		current.Budget = f
	}

	return UpdateClientRequestFull(id, current)
}

// ----------------- DELETE -----------------

func DeleteClientRequest(id int) error {

	// существует ли
	var exists bool
	err := database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM client_requests WHERE request_id = $1)`,
		id,
	).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("not found")
	}

	// есть ли сделки
	var dealsCnt int
	err = database.DB.QueryRow(
		`SELECT COUNT(*) FROM deals WHERE request_id = $1`,
		id,
	).Scan(&dealsCnt)
	if err == nil && dealsCnt > 0 {
		return errors.New("request has related deals")
	}

	_, err = database.DB.Exec(
		`DELETE FROM client_requests WHERE request_id = $1`,
		id,
	)
	return err
}
