package executor

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"marketplace_of_services/database"
	executor "marketplace_of_services/models/executor"
	models "marketplace_of_services/models/executor"
)

var ErrNotFound = errors.New("not found")

func isValidPortfolioType(portfolioType string) bool {
	value := strings.ToLower(strings.TrimSpace(portfolioType))
	return value == "link" || value == "file" || value == "image"

}

// ----------------- GET -----------------

func GetExecutorPortfolioFull(page, limit int, filterType, searchTitle string) ([]executor.ExecutorPortfolio, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	filterType = strings.ToLower(strings.TrimSpace(filterType))
	searchTitle = strings.TrimSpace(searchTitle)

	whereParts := []string{}
	args := []any{}
	argIndex := 1

	if filterType != "" {
		if !isValidPortfolioType(filterType) {
			return nil, errors.New("invalid type (use link|file)")
		}
		whereParts = append(whereParts, fmt.Sprintf("portfolio_type = $%d", argIndex))
		args = append(args, filterType)
		argIndex++
	}

	if searchTitle != "" {
		whereParts = append(whereParts, fmt.Sprintf("portfolio_title ILIKE $%d", argIndex))
		args = append(args, "%"+searchTitle+"%")
		argIndex++
	}

	whereSQL := ""
	if len(whereParts) > 0 {
		whereSQL = "WHERE " + strings.Join(whereParts, " AND ")
	}

	query := `
		SELECT portfolio_id, executor_id, portfolio_title, portfolio_type, portfolio_value,
		       COALESCE(portfolio_description, '') AS portfolio_description,
		       created_at
		FROM executor_portfolio
	` + whereSQL + `
		ORDER BY created_at DESC, portfolio_id DESC
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]executor.ExecutorPortfolio, 0)
	for rows.Next() {
		var item executor.ExecutorPortfolio
		if err := rows.Scan(
			&item.PortfolioID,
			&item.ExecutorID,
			&item.PortfolioTitle,
			&item.PortfolioType,
			&item.PortfolioValue,
			&item.PortfolioDescription,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

// ----------------- GET -----------------

func GetExecutorPortfolioID(portfolioID int) (executor.ExecutorPortfolio, error) {
	if portfolioID <= 0 {
		return executor.ExecutorPortfolio{}, errors.New("portfolio_id must be > 0")
	}

	var item executor.ExecutorPortfolio
	err := database.DB.QueryRow(`
		SELECT portfolio_id, executor_id, portfolio_title, portfolio_type, portfolio_value,
		       COALESCE(portfolio_description, '') AS portfolio_description,
		       created_at
		FROM executor_portfolio
		WHERE portfolio_id = $1
	`, portfolioID).Scan(
		&item.PortfolioID,
		&item.ExecutorID,
		&item.PortfolioTitle,
		&item.PortfolioType,
		&item.PortfolioValue,
		&item.PortfolioDescription,
		&item.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return executor.ExecutorPortfolio{}, ErrNotFound
	}
	return item, err
}

// ----------------- POST -----------------

func CreateExecutorPortfolio(executorID int, input executor.ExecutorPortfolio) (executor.ExecutorPortfolio, error) {
	portfolioTitle := strings.TrimSpace(input.PortfolioTitle)
	portfolioType := strings.ToLower(strings.TrimSpace(input.PortfolioType))
	portfolioValue := strings.TrimSpace(input.PortfolioValue)
	portfolioDescription := input.PortfolioDescription

	if executorID <= 0 {
		return executor.ExecutorPortfolio{}, errors.New("executor_id must be > 0")
	}
	if portfolioTitle == "" || len(portfolioTitle) > 120 {
		return executor.ExecutorPortfolio{}, errors.New("portfolio_title is required (max 120)")
	}
	if !isValidPortfolioType(portfolioType) {
		return executor.ExecutorPortfolio{}, errors.New("portfolio_type must be link, file, or image")
	}
	if portfolioValue == "" || len(portfolioValue) > 255 {
		return executor.ExecutorPortfolio{}, errors.New("portfolio_value is required (max 255)")
	}

	var created executor.ExecutorPortfolio
	err := database.DB.QueryRow(`
		INSERT INTO executor_portfolio (executor_id, portfolio_title, portfolio_type, portfolio_value, portfolio_description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING portfolio_id, executor_id, portfolio_title, portfolio_type, portfolio_value,
		          COALESCE(portfolio_description, '') AS portfolio_description,
		          created_at
	`, executorID, portfolioTitle, portfolioType, portfolioValue, portfolioDescription).Scan(
		&created.PortfolioID,
		&created.ExecutorID,
		&created.PortfolioTitle,
		&created.PortfolioType,
		&created.PortfolioValue,
		&created.PortfolioDescription,
		&created.CreatedAt,
	)

	if err != nil {
		return executor.ExecutorPortfolio{}, err
	}
	return created, nil
}

// ----------------- PUT -----------------

func UpdateExecutorPortfolioFull(portfolioID int, payload models.ExecutorPortfolio) (models.ExecutorPortfolio, error) {
	var updated models.ExecutorPortfolio

	err := database.DB.QueryRow(
		`UPDATE executor_portfolio
		 SET portfolio_title = $1,
		     portfolio_type = $2,
		     portfolio_value = $3,
		     portfolio_description = $4
		 WHERE portfolio_id = $5
		 RETURNING portfolio_id, executor_id, portfolio_title, portfolio_type,
		           portfolio_value, COALESCE(portfolio_description, ''), created_at`,
		payload.PortfolioTitle,
		payload.PortfolioType,
		payload.PortfolioValue,
		payload.PortfolioDescription,
		portfolioID,
	).Scan(
		&updated.PortfolioID,
		&updated.ExecutorID,
		&updated.PortfolioTitle,
		&updated.PortfolioType,
		&updated.PortfolioValue,
		&updated.PortfolioDescription,
		&updated.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return models.ExecutorPortfolio{}, ErrNotFound
	}
	if err != nil {
		return models.ExecutorPortfolio{}, err
	}
	return updated, nil
}

// ----------------- PATCH -----------------

func UpdateExecutorPortfolio(
	portfolioID int,
	patchData map[string]any,
) (models.ExecutorPortfolio, error) {

	allowedFields := map[string]bool{
		"portfolio_title":       true,
		"portfolio_type":        true,
		"portfolio_value":       true,
		"portfolio_description": true,
	}

	updateParts := make([]string, 0)
	queryArgs := make([]any, 0)
	argPosition := 1

	for fieldName, fieldValue := range patchData {

		if !allowedFields[fieldName] {
			return models.ExecutorPortfolio{}, errors.New("field not allowed: " + fieldName)
		}

		// Валидации
		if fieldName == "portfolio_type" {
			typeValue, ok := fieldValue.(string)
			if !ok || !isValidPortfolioType(typeValue) {
				return models.ExecutorPortfolio{}, errors.New("invalid portfolio_type")
			}
		}

		updateParts = append(updateParts, fmt.Sprintf("%s = $%d", fieldName, argPosition))
		queryArgs = append(queryArgs, fieldValue)
		argPosition++
	}

	if len(updateParts) == 0 {
		return models.ExecutorPortfolio{}, errors.New("empty patch body")
	}

	queryArgs = append(queryArgs, portfolioID)
	wherePosition := len(queryArgs)

	updateQuery := fmt.Sprintf(`
		UPDATE executor_portfolio
		SET %s
		WHERE portfolio_id = $%d
		RETURNING portfolio_id, executor_id, portfolio_title,
		          portfolio_type, portfolio_value,
		          COALESCE(portfolio_description, ''),
		          created_at
	`,
		strings.Join(updateParts, ", "),
		wherePosition,
	)

	var updatedPortfolio models.ExecutorPortfolio

	err := database.DB.QueryRow(updateQuery, queryArgs...).Scan(
		&updatedPortfolio.PortfolioID,
		&updatedPortfolio.ExecutorID,
		&updatedPortfolio.PortfolioTitle,
		&updatedPortfolio.PortfolioType,
		&updatedPortfolio.PortfolioValue,
		&updatedPortfolio.PortfolioDescription,
		&updatedPortfolio.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return models.ExecutorPortfolio{}, ErrNotFound
	}

	return updatedPortfolio, err
}

// ----------------- DELETE -----------------

func DeleteExecutorPortfolio(executorID, portfolioID int) error {
	if executorID <= 0 {
		return errors.New("executor_id must be > 0")
	}
	if portfolioID <= 0 {
		return errors.New("portfolio_id must be > 0")
	}

	result, err := database.DB.Exec(`
		DELETE FROM executor_portfolio
		WHERE executor_id = $1 AND portfolio_id = $2
	`, executorID, portfolioID)
	if err != nil {
		return err
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
