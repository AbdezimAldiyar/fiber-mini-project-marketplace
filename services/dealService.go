package services

import (
	"database/sql"
	"errors"
	"time"

	"marketplace_of_services/database"
	"marketplace_of_services/models"
)

var ErrDealNotFound = errors.New("deal not found")

// ----------------- GET -----------------

func GetDealByID(dealID int) (models.Deal, error) {
	var deal models.Deal

	query := `
		SELECT deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
		FROM deals
		WHERE deal_id = $1
	`

	err := database.DB.QueryRow(query, dealID).Scan(
		&deal.DealID,
		&deal.RequestID,
		&deal.ExecutorID,
		&deal.AgreedPrice,
		&deal.Status,
		&deal.CreatedAt,
		&deal.ClosedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Deal{}, ErrDealNotFound
	}
	if err != nil {
		return models.Deal{}, err
	}

	return deal, nil
}

// ----------------- GET -----------------

func GetDealsPaginated(
	page, limit int,
	status string,
	executorID int,
	requestID int,
	minPrice float64,
	maxPrice float64,
) ([]models.Deal, int, error) {

	// защита от кривых параметров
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

	query := `
		SELECT deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
		FROM deals
		WHERE ($1 = '' OR status::text = $1)
		  AND ($2 = 0 OR executor_id = $2)
		  AND ($3 = 0 OR request_id = $3)
		  AND agreed_price >= $4
		  AND ($5 = 0 OR agreed_price <= $5)
		ORDER BY deal_id DESC
		LIMIT $6 OFFSET $7
	`

	rows, err := database.DB.Query(query, status, executorID, requestID, minPrice, maxPrice, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.Deal, 0, limit)

	for rows.Next() {
		var d models.Deal
		if err := rows.Scan(
			&d.DealID,
			&d.RequestID,
			&d.ExecutorID,
			&d.AgreedPrice,
			&d.Status,
			&d.CreatedAt,
			&d.ClosedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, d)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*)
		FROM deals
		WHERE ($1 = '' OR status::text = $1)
		  AND ($2 = 0 OR executor_id = $2)
		  AND ($3 = 0 OR request_id = $3)
		  AND agreed_price >= $4
		  AND ($5 = 0 OR agreed_price <= $5)
	`

	var total int
	if err := database.DB.QueryRow(countQuery, status, executorID, requestID, minPrice, maxPrice).Scan(&total); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- GET -----------------

func GetDealsByExecutorID(executorID int) ([]models.Deal, error) {
	query := `
		SELECT deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
		FROM deals
		WHERE executor_id = $1
		ORDER BY deal_id DESC
	`

	rows, err := database.DB.Query(query, executorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.Deal{}
	for rows.Next() {
		var d models.Deal
		if err := rows.Scan(
			&d.DealID,
			&d.RequestID,
			&d.ExecutorID,
			&d.AgreedPrice,
			&d.Status,
			&d.CreatedAt,
			&d.ClosedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, d)
	}

	return items, nil
}

// ----------------- GET -----------------

func GetDealsByRequestID(requestID int) ([]models.Deal, error) {
	query := `
		SELECT deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
		FROM deals
		WHERE request_id = $1
		ORDER BY deal_id DESC
	`

	rows, err := database.DB.Query(query, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.Deal{}
	for rows.Next() {
		var d models.Deal
		if err := rows.Scan(
			&d.DealID,
			&d.RequestID,
			&d.ExecutorID,
			&d.AgreedPrice,
			&d.Status,
			&d.CreatedAt,
			&d.ClosedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, d)
	}

	return items, nil
}

// ----------------- POST -----------------

func CreateDeal(newDeal models.Deal) (models.Deal, error) {
	query := `
		INSERT INTO deals (request_id, executor_id, agreed_price, status)
		VALUES ($1, $2, $3, $4)
		RETURNING deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
	`

	var createdDeal models.Deal
	err := database.DB.QueryRow(
		query,
		newDeal.RequestID,
		newDeal.ExecutorID,
		newDeal.AgreedPrice,
		newDeal.Status,
	).Scan(
		&createdDeal.DealID,
		&createdDeal.RequestID,
		&createdDeal.ExecutorID,
		&createdDeal.AgreedPrice,
		&createdDeal.Status,
		&createdDeal.CreatedAt,
		&createdDeal.ClosedAt,
	)
	if err != nil {
		return models.Deal{}, err
	}

	return createdDeal, nil
}

// ----------------- PUT -----------------

func UpdateDealFull(dealID int, updatedDeal models.Deal) (models.Deal, error) {
	currentDeal, err := GetDealByID(dealID)
	if err != nil {
		return models.Deal{}, err
	}

	if updatedDeal.Status == "done" {
		if currentDeal.ClosedAt == nil {
			now := time.Now()
			updatedDeal.ClosedAt = &now
		} else {
			updatedDeal.ClosedAt = currentDeal.ClosedAt
		}
	} else {
		updatedDeal.ClosedAt = nil
	}

	query := `
		UPDATE deals
		SET request_id = $1,
		    executor_id = $2,
		    agreed_price = $3,
		    status = $4,
		    closed_at = $5
		WHERE deal_id = $6
		RETURNING deal_id, request_id, executor_id, agreed_price, status, created_at, closed_at
	`

	var savedDeal models.Deal
	err = database.DB.QueryRow(
		query,
		updatedDeal.RequestID,
		updatedDeal.ExecutorID,
		updatedDeal.AgreedPrice,
		updatedDeal.Status,
		updatedDeal.ClosedAt,
		dealID,
	).Scan(
		&savedDeal.DealID,
		&savedDeal.RequestID,
		&savedDeal.ExecutorID,
		&savedDeal.AgreedPrice,
		&savedDeal.Status,
		&savedDeal.CreatedAt,
		&savedDeal.ClosedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Deal{}, ErrDealNotFound
	}
	if err != nil {
		return models.Deal{}, err
	}

	return savedDeal, nil
}

// ----------------- PATCH -----------------

func UpdateDeal(dealID int, patchData map[string]interface{}) (models.Deal, error) {
	existingDeal, err := GetDealByID(dealID)
	if err != nil {
		return models.Deal{}, err
	}

	if requestIDValue, exists := patchData["request_id"]; exists {
		requestIDFloat, ok := requestIDValue.(float64)
		if !ok {
			return models.Deal{}, errors.New("request_id must be a number")
		}
		existingDeal.RequestID = int(requestIDFloat)
	}

	if executorIDValue, exists := patchData["executor_id"]; exists {
		executorIDFloat, ok := executorIDValue.(float64)
		if !ok {
			return models.Deal{}, errors.New("executor_id must be a number")
		}
		existingDeal.ExecutorID = int(executorIDFloat)
	}

	if agreedPriceValue, exists := patchData["agreed_price"]; exists {
		agreedPriceFloat, ok := agreedPriceValue.(float64)
		if !ok {
			return models.Deal{}, errors.New("agreed_price must be a number")
		}
		existingDeal.AgreedPrice = agreedPriceFloat
	}

	if statusValue, exists := patchData["status"]; exists {
		statusString, ok := statusValue.(string)
		if !ok {
			return models.Deal{}, errors.New("status must be a string")
		}
		existingDeal.Status = statusString
	}

	if _, exists := patchData["closed_at"]; exists {
		return models.Deal{}, errors.New("closed_at cannot be set manually")
	}

	return UpdateDealFull(dealID, existingDeal)
}

// ----------------- DELETE -----------------

func DeleteDeal(dealID int) error {
	deleteQuery := `DELETE FROM deals WHERE deal_id = $1`

	result, err := database.DB.Exec(deleteQuery, dealID)
	if err != nil {
		return err
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affectedRows == 0 {
		return ErrDealNotFound
	}

	return nil
}
