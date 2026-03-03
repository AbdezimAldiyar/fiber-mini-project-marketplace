package executor

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	execModels "marketplace_of_services/models/executor"
)

var (
	ErrExecutorNotFound           = errors.New("executor not found")
	ErrExecutorHasActiveRelations = errors.New("executor has active related records")
)

// ----------------- GET -----------------

func GetExecutorByID(executorID int) (execModels.Executor, error) {
	var ex execModels.Executor

	const q = `
		SELECT executor_id, executor_name, email, executor_password, created_at, rating, completed_orders
		FROM executors
		WHERE executor_id = $1
	`

	err := database.DB.QueryRow(q, executorID).Scan(
		&ex.ExecutorID,
		&ex.ExecutorName,
		&ex.Email,
		&ex.ExecutorPassword,
		&ex.CreatedAt,
		&ex.Rating,
		&ex.CompletedOrders,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.Executor{}, ErrExecutorNotFound
	}
	if err != nil {
		return execModels.Executor{}, err
	}

	return ex, nil
}

// GET /executors?page=1&limit=10&name=ser&email=@mail.com&min_rating=0&max_rating=5
func GetExecutorsPaginated(
	page, limit int,
	name string,
	email string,
	minRating float64,
	maxRating float64,
) ([]execModels.Executor, int, error) {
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

	const q = `
		SELECT executor_id, executor_name, email, executor_password, created_at, rating, completed_orders
		FROM executors
		WHERE ($1 = '' OR executor_name ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR email ILIKE '%' || $2 || '%')
		  AND rating >= $3
		  AND ($4 = 0 OR rating <= $4)
		ORDER BY executor_id DESC
		LIMIT $5 OFFSET $6
	`

	rows, err := database.DB.Query(q, name, email, minRating, maxRating, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]execModels.Executor, 0, limit)
	for rows.Next() {
		var ex execModels.Executor
		if err := rows.Scan(
			&ex.ExecutorID,
			&ex.ExecutorName,
			&ex.Email,
			&ex.ExecutorPassword,
			&ex.CreatedAt,
			&ex.Rating,
			&ex.CompletedOrders,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, ex)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	const countQ = `
		SELECT COUNT(*)
		FROM executors
		WHERE ($1 = '' OR executor_name ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR email ILIKE '%' || $2 || '%')
		  AND rating >= $3
		  AND ($4 = 0 OR rating <= $4)
	`

	var total int
	if err := database.DB.QueryRow(countQ, name, email, minRating, maxRating).Scan(&total); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- POST -----------------

func CreateExecutor(newEx execModels.Executor) (execModels.Executor, error) {
	const q = `
		INSERT INTO executors (executor_name, email, executor_password)
		VALUES ($1, $2, $3)
		RETURNING executor_id, executor_name, email, executor_password, created_at, rating, completed_orders
	`

	var created execModels.Executor
	err := database.DB.QueryRow(q, newEx.ExecutorName, newEx.Email, newEx.ExecutorPassword).Scan(
		&created.ExecutorID,
		&created.ExecutorName,
		&created.Email,
		&created.ExecutorPassword,
		&created.CreatedAt,
		&created.Rating,
		&created.CompletedOrders,
	)
	if err != nil {
		return execModels.Executor{}, err
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateExecutorFull(executorID int, payload execModels.Executor) (execModels.Executor, error) {
	current, err := GetExecutorByID(executorID)
	if err != nil {
		return execModels.Executor{}, err
	}

	if strings.TrimSpace(payload.ExecutorName) == "" {
		payload.ExecutorName = current.ExecutorName
	}
	if strings.TrimSpace(payload.Email) == "" {
		payload.Email = current.Email
	}
	if payload.ExecutorPassword == "" {
		payload.ExecutorPassword = current.ExecutorPassword
	}

	// ВАЖНО: это “PUT как merge”. Если хочешь разрешить ставить rating=0, делай строгий PUT.
	if payload.Rating == 0 {
		payload.Rating = current.Rating
	}
	if payload.CompletedOrders == 0 {
		payload.CompletedOrders = current.CompletedOrders
	}

	const q = `
		UPDATE executors
		SET executor_name = $1,
		    email = $2,
		    executor_password = $3,
		    rating = $4,
		    completed_orders = $5
		WHERE executor_id = $6
		RETURNING executor_id, executor_name, email, executor_password, created_at, rating, completed_orders
	`

	var saved execModels.Executor
	err = database.DB.QueryRow(
		q,
		payload.ExecutorName,
		payload.Email,
		payload.ExecutorPassword,
		payload.Rating,
		payload.CompletedOrders,
		executorID,
	).Scan(
		&saved.ExecutorID,
		&saved.ExecutorName,
		&saved.Email,
		&saved.ExecutorPassword,
		&saved.CreatedAt,
		&saved.Rating,
		&saved.CompletedOrders,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.Executor{}, ErrExecutorNotFound
	}
	if err != nil {
		return execModels.Executor{}, err
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateExecutor(executorID int, patch map[string]any) (execModels.Executor, error) {
	ex, err := GetExecutorByID(executorID)
	if err != nil {
		return execModels.Executor{}, err
	}

	if v, ok := patch["executor_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.Executor{}, errors.New("executor_name must be a string")
		}
		ex.ExecutorName = s
	}

	if v, ok := patch["email"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.Executor{}, errors.New("email must be a string")
		}
		ex.Email = s
	}

	if v, ok := patch["executor_password"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.Executor{}, errors.New("executor_password must be a string")
		}
		ex.ExecutorPassword = s
	}

	if v, ok := patch["rating"]; ok {
		f, ok := v.(float64)
		if !ok {
			return execModels.Executor{}, errors.New("rating must be a number")
		}
		ex.Rating = f
	}

	if v, ok := patch["completed_orders"]; ok {
		f, ok := v.(float64)
		if ok {
			ex.CompletedOrders = int(f)
		} else if i, ok := v.(int); ok {
			ex.CompletedOrders = i
		} else {
			return execModels.Executor{}, errors.New("completed_orders must be a number")
		}
	}

	if _, exists := patch["created_at"]; exists {
		return execModels.Executor{}, errors.New("created_at cannot be updated")
	}
	if _, exists := patch["executor_id"]; exists {
		return execModels.Executor{}, errors.New("executor_id cannot be updated")
	}

	return UpdateExecutorFull(executorID, ex)
}

// ----------------- DELETE -----------------

func DeleteExecutor(executorID int) error {
	// проверяем, что executor существует
	var exists bool
	if err := database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM executors WHERE executor_id = $1)`,
		executorID,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrExecutorNotFound
	}

	// active deals
	var activeDeals int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM deals WHERE executor_id = $1 AND status = 'active'`,
		executorID,
	).Scan(&activeDeals); err != nil {
		return err
	}
	if activeDeals > 0 {
		return ErrExecutorHasActiveRelations
	}

	// active requests
	var activeRequests int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM requests WHERE executor_id = $1 AND status = 'active'`,
		executorID,
	).Scan(&activeRequests); err != nil {
		return err
	}
	if activeRequests > 0 {
		return ErrExecutorHasActiveRelations
	}

	res, err := database.DB.Exec(`DELETE FROM executors WHERE executor_id = $1`, executorID)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return ErrExecutorNotFound
	}

	return nil
}
