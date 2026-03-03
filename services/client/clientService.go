package client

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	clientModel "marketplace_of_services/models/client"
)

var (
	ErrClientNotFound           = errors.New("client not found")
	ErrClientHasActiveRelations = errors.New("client has active related records")
	ErrClientHasAnyRelations    = errors.New("client has related records")
)

// ----------------- GET -----------------

func GetClientByID(clientID int) (clientModel.Client, error) {
	var cl clientModel.Client

	q := `
		SELECT client_id, client_name, email, client_password, created_at, created_requests, client_rating
		FROM clients
		WHERE client_id = $1
	`

	err := database.DB.QueryRow(q, clientID).Scan(
		&cl.ClientID,
		&cl.ClientName,
		&cl.Email,
		&cl.ClientPassword,
		&cl.CreatedAt,
		&cl.CreatedRequests,
		&cl.ClientRating,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModel.Client{}, ErrClientNotFound
	}
	if err != nil {
		return clientModel.Client{}, err
	}

	return cl, nil
}

// GET /clients?page=1&limit=10&name=ali&email=@mail.com&min_rating=0&max_rating=5
func GetClientFull(
	page, limit int,
	name string,
	email string,
	minRating float64,
	maxRating float64,
) ([]clientModel.Client, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	q := `
		SELECT client_id, client_name, email, client_password, created_at, created_requests, client_rating
		FROM clients
		WHERE ($1 = '' OR client_name ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR email ILIKE '%' || $2 || '%')
		  AND client_rating >= $3
		  AND ($4 = 0 OR client_rating <= $4)
		ORDER BY client_id DESC
		LIMIT $5 OFFSET $6
	`

	rows, err := database.DB.Query(q, name, email, minRating, maxRating, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]clientModel.Client, 0, limit)
	for rows.Next() {
		var cl clientModel.Client
		if err := rows.Scan(
			&cl.ClientID,
			&cl.ClientName,
			&cl.Email,
			&cl.ClientPassword,
			&cl.CreatedAt,
			&cl.CreatedRequests,
			&cl.ClientRating,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, cl)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	countQ := `
		SELECT COUNT(*)
		FROM clients
		WHERE ($1 = '' OR client_name ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR email ILIKE '%' || $2 || '%')
		  AND client_rating >= $3
		  AND ($4 = 0 OR client_rating <= $4)
	`

	var total int
	if err := database.DB.QueryRow(countQ, name, email, minRating, maxRating).Scan(&total); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- POST -----------------

func CreateClient(newCl clientModel.Client) (clientModel.Client, error) {
	q := `
	INSERT INTO clients (client_name, email, client_password)
	VALUES ($1, $2, $3)
	RETURNING client_id, client_name, email, client_password, created_at, created_requests, client_rating
	`

	var created clientModel.Client
	err := database.DB.QueryRow(
		q,
		strings.TrimSpace(newCl.ClientName),
		strings.TrimSpace(newCl.Email),
		newCl.ClientPassword,
	).Scan(
		&created.ClientID,
		&created.ClientName,
		&created.Email,
		&created.ClientPassword,
		&created.CreatedAt,
		&created.CreatedRequests,
		&created.ClientRating,
	)
	if err != nil {
		return clientModel.Client{}, err
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateClientFull(clientID int, payload clientModel.Client) (clientModel.Client, error) {
	current, err := GetClientByID(clientID)
	if err != nil {
		return clientModel.Client{}, err
	}

	if strings.TrimSpace(payload.ClientName) == "" {
		payload.ClientName = current.ClientName
	}
	if strings.TrimSpace(payload.Email) == "" {
		payload.Email = current.Email
	}
	if payload.ClientPassword == "" {
		payload.ClientPassword = current.ClientPassword
	}
	// если не передали — оставляем текущее
	if payload.CreatedRequests == 0 {
		payload.CreatedRequests = current.CreatedRequests
	}
	if payload.ClientRating == 0 {
		payload.ClientRating = current.ClientRating
	}

	q := `
		UPDATE clients
		SET client_name = $1,
		    email = $2,
		    client_password = $3,
		    created_requests = $4,
		    client_rating = $5
		WHERE client_id = $6
		RETURNING client_id, client_name, email, client_password, created_at, created_requests, client_rating
	`

	var saved clientModel.Client
	err = database.DB.QueryRow(
		q,
		strings.TrimSpace(payload.ClientName),
		strings.TrimSpace(payload.Email),
		payload.ClientPassword,
		payload.CreatedRequests,
		payload.ClientRating,
		clientID,
	).Scan(
		&saved.ClientID,
		&saved.ClientName,
		&saved.Email,
		&saved.ClientPassword,
		&saved.CreatedAt,
		&saved.CreatedRequests,
		&saved.ClientRating,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModel.Client{}, ErrClientNotFound
	}
	if err != nil {
		return clientModel.Client{}, err
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateClient(clientID int, patch map[string]any) (clientModel.Client, error) {
	cl, err := GetClientByID(clientID)
	if err != nil {
		return clientModel.Client{}, err
	}

	if v, ok := patch["client_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModel.Client{}, errors.New("client_name must be a string")
		}
		cl.ClientName = s
	}

	if v, ok := patch["email"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModel.Client{}, errors.New("email must be a string")
		}
		cl.Email = s
	}

	if v, ok := patch["client_password"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModel.Client{}, errors.New("client_password must be a string")
		}
		cl.ClientPassword = s
	}

	if v, ok := patch["created_requests"]; ok {
		// из JSON числа приходят как float64
		f, ok := v.(float64)
		if !ok {
			return clientModel.Client{}, errors.New("created_requests must be a number")
		}
		cl.CreatedRequests = int(f)
	}

	if v, ok := patch["client_rating"]; ok {
		f, ok := v.(float64)
		if !ok {
			return clientModel.Client{}, errors.New("client_rating must be a number")
		}
		cl.ClientRating = f
	}

	if _, exists := patch["created_at"]; exists {
		return clientModel.Client{}, errors.New("created_at cannot be updated")
	}
	if _, exists := patch["client_id"]; exists {
		return clientModel.Client{}, errors.New("client_id cannot be updated")
	}

	return UpdateClientFull(clientID, cl)
}

// ----------------- DELETE -----------------

func DeleteClient(clientID int) error {
	// существует ли клиент
	var exists bool
	if err := database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM clients WHERE client_id = $1)`,
		clientID,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrClientNotFound
	}

	// есть ли связанные заявки любые
	var requestsCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_requests WHERE client_id = $1`,
		clientID,
	).Scan(&requestsCnt); err != nil {
		return err
	}
	if requestsCnt > 0 {
		return ErrClientHasAnyRelations
	}

	// есть ли финансы клиента (если таблица существует)

	var financesCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_finances WHERE client_id = $1`,
		clientID,
	).Scan(&financesCnt); err == nil {
		if financesCnt > 0 {
			return ErrClientHasAnyRelations
		}
	}

	// есть ли профиль клиента (если таблица существует)
	var profileCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_profile WHERE client_id = $1`,
		clientID,
	).Scan(&profileCnt); err == nil {
		if profileCnt > 0 {
			return ErrClientHasAnyRelations
		}
	}

	// есть ли сделки

	var dealsCnt int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM deals WHERE client_id = $1`,
		clientID,
	).Scan(&dealsCnt); err == nil {
		if dealsCnt > 0 {
			return ErrClientHasAnyRelations
		}
	}

	// удаляем
	res, err := database.DB.Exec(`DELETE FROM clients WHERE client_id = $1`, clientID)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return ErrClientNotFound
	}
	return nil
}
