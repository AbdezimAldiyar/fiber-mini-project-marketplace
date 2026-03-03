package executor

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	execModels "marketplace_of_services/models/executor"
)

var ErrExecutorOfferNotFound = errors.New("executor offer not found")

// ----------------- GET -----------------

func GetExecutorOffersFull(page, limit int) ([]execModels.ExecutorOffer, error) {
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

	rows, err := database.DB.Query(`
		SELECT offer_id, request_id, executor_id, offer_price, comment, status, created_at
		FROM executor_offers
		ORDER BY offer_id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]execModels.ExecutorOffer, 0, limit)
	for rows.Next() {
		var it execModels.ExecutorOffer
		if err := rows.Scan(
			&it.OfferID,
			&it.RequestID,
			&it.ExecutorID,
			&it.OfferPrice,
			&it.Comment,
			&it.Status,
			&it.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ----------------- GET -----------------

func GetExecutorOfferByID(offerID int64) (execModels.ExecutorOffer, error) {
	if offerID <= 0 {
		return execModels.ExecutorOffer{}, errors.New("offer_id must be > 0")
	}

	var it execModels.ExecutorOffer
	err := database.DB.QueryRow(`
		SELECT offer_id, request_id, executor_id, offer_price, comment, status, created_at
		FROM executor_offers
		WHERE offer_id = $1
	`, offerID).Scan(
		&it.OfferID,
		&it.RequestID,
		&it.ExecutorID,
		&it.OfferPrice,
		&it.Comment,
		&it.Status,
		&it.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorOffer{}, ErrExecutorOfferNotFound
	}
	if err != nil {
		return execModels.ExecutorOffer{}, err
	}
	return it, nil
}

// ----------------- POST -----------------

func CreateExecutorOffer(input execModels.ExecutorOffer) (execModels.ExecutorOffer, error) {
	if input.RequestID <= 0 || input.ExecutorID <= 0 {
		return execModels.ExecutorOffer{}, errors.New("request_id and executor_id must be > 0")
	}
	if input.OfferPrice < 0 {
		return execModels.ExecutorOffer{}, errors.New("offer_price must be >= 0")
	}

	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status == "" {
		status = "sent"
	}
	comment := strings.TrimSpace(input.Comment)

	var created execModels.ExecutorOffer
	err := database.DB.QueryRow(`
		INSERT INTO executor_offers (request_id, executor_id, offer_price, comment, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING offer_id, request_id, executor_id, offer_price, comment, status, created_at
	`,
		input.RequestID,
		input.ExecutorID,
		input.OfferPrice,
		comment,
		status,
	).Scan(
		&created.OfferID,
		&created.RequestID,
		&created.ExecutorID,
		&created.OfferPrice,
		&created.Comment,
		&created.Status,
		&created.CreatedAt,
	)
	if err != nil {
		return execModels.ExecutorOffer{}, err
	}
	return created, nil
}

// ----------------- PUT -----------------

func UpdateExecutorOfferFull(offerID int64, payload execModels.ExecutorOffer) (execModels.ExecutorOffer, error) {
	if offerID <= 0 {
		return execModels.ExecutorOffer{}, errors.New("offer_id must be > 0")
	}
	if payload.OfferPrice < 0 {
		return execModels.ExecutorOffer{}, errors.New("offer_price must be >= 0")
	}

	status := strings.ToLower(strings.TrimSpace(payload.Status))
	if status == "" {
		status = "sent"
	}
	comment := strings.TrimSpace(payload.Comment)

	var updated execModels.ExecutorOffer
	err := database.DB.QueryRow(`
		UPDATE executor_offers
		SET offer_price = $1,
		    comment = $2,
		    status = $3
		WHERE offer_id = $4
		RETURNING offer_id, request_id, executor_id, offer_price, comment, status, created_at
	`,
		payload.OfferPrice,
		comment,
		status,
		offerID,
	).Scan(
		&updated.OfferID,
		&updated.RequestID,
		&updated.ExecutorID,
		&updated.OfferPrice,
		&updated.Comment,
		&updated.Status,
		&updated.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorOffer{}, ErrExecutorOfferNotFound
	}
	if err != nil {
		return execModels.ExecutorOffer{}, err
	}
	return updated, nil
}

// ----------------- PATCH -----------------

func UpdateExecutorOffer(offerID int64, patch map[string]any) (execModels.ExecutorOffer, error) {
	if offerID <= 0 {
		return execModels.ExecutorOffer{}, errors.New("offer_id must be > 0")
	}

	current, err := GetExecutorOfferByID(offerID)
	if err != nil {
		return execModels.ExecutorOffer{}, err
	}

	// Запрещённые поля
	if _, ok := patch["offer_id"]; ok {
		return execModels.ExecutorOffer{}, errors.New("offer_id cannot be updated")
	}
	if _, ok := patch["request_id"]; ok {
		return execModels.ExecutorOffer{}, errors.New("request_id cannot be updated")
	}
	if _, ok := patch["executor_id"]; ok {
		return execModels.ExecutorOffer{}, errors.New("executor_id cannot be updated")
	}
	if _, ok := patch["created_at"]; ok {
		return execModels.ExecutorOffer{}, errors.New("created_at cannot be updated")
	}

	// Разрешённые и типы
	if v, ok := patch["offer_price"]; ok {
		f, ok := v.(float64) // для map BodyParser обычно float64
		if !ok {
			return execModels.ExecutorOffer{}, errors.New("offer_price must be a number")
		}
		if f < 0 {
			return execModels.ExecutorOffer{}, errors.New("offer_price must be >= 0")
		}
		current.OfferPrice = f
	}

	if v, ok := patch["comment"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorOffer{}, errors.New("comment must be a string")
		}
		current.Comment = strings.TrimSpace(s)
	}

	if v, ok := patch["status"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorOffer{}, errors.New("status must be a string")
		}
		status := strings.ToLower(strings.TrimSpace(s))
		if status == "" {
			status = "sent"
		}
		current.Status = status
	}

	// Сохраняем через Full (один UPDATE + RETURNING)
	return UpdateExecutorOfferFull(offerID, current)
}

// ----------------- DELETE -----------------

func DeleteExecutorOffer(offerID int64) error {
	if offerID <= 0 {
		return errors.New("offer_id must be > 0")
	}

	res, err := database.DB.Exec(`DELETE FROM executor_offers WHERE offer_id = $1`, offerID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrExecutorOfferNotFound
	}
	return nil
}
