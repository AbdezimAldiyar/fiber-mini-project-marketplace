// services/categories/categoryService.go
package services

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	catModels "marketplace_of_services/models"
)

var (
	ErrCategoryNotFound = errors.New("not found")
	ErrCategoryLocked   = errors.New("category has related requests or deals")
)

// Дополнительная функция

// true = есть хотя бы 1 заявка в этой категории ИЛИ есть сделка по заявкам этой категории
func categoryLocked(categoryID int) (bool, error) {
	var cnt int
	err := database.DB.QueryRow(
		`SELECT COUNT(*)
		   FROM client_requests r
		   LEFT JOIN deals d ON d.request_id = r.request_id
		  WHERE r.category_id = $1`,
		categoryID,
	).Scan(&cnt)
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// ----------------- GET -----------------

func GetAllCategories(limit, offset int, active *bool) ([]catModels.Category, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	query := `
		SELECT category_id, category_name, is_active, created_at, parent_category_id
		FROM categories
	`
	args := []any{}

	if active != nil {
		query += ` WHERE is_active = $1`
		args = append(args, *active)
		query += ` ORDER BY category_id ASC LIMIT $2 OFFSET $3`
		args = append(args, limit, offset)
	} else {
		query += ` ORDER BY category_id ASC LIMIT $1 OFFSET $2`
		args = append(args, limit, offset)
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []catModels.Category
	for rows.Next() {
		var it catModels.Category
		var parent sql.NullInt64

		if err := rows.Scan(
			&it.CategoryID,
			&it.CategoryName,
			&it.IsActive,
			&it.CreatedAt,
			&parent,
		); err != nil {
			return nil, err
		}

		if parent.Valid {
			v := parent.Int64
			it.ParentCategoryID = &v
		}

		list = append(list, it)
	}

	return list, rows.Err()
}

// ----------------- GET -----------------

func GetCategoryByID(id int) (catModels.Category, error) {
	query := `
		SELECT category_id, category_name, is_active, created_at, parent_category_id
		FROM categories
		WHERE category_id = $1
	`

	var it catModels.Category
	var parent sql.NullInt64

	err := database.DB.QueryRow(query, id).Scan(
		&it.CategoryID,
		&it.CategoryName,
		&it.IsActive,
		&it.CreatedAt,
		&parent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return catModels.Category{}, ErrCategoryNotFound
	}
	if err != nil {
		return catModels.Category{}, err
	}

	if parent.Valid {
		v := parent.Int64
		it.ParentCategoryID = &v
	}

	return it, nil
}

// ----------------- POST -----------------

func CreateCategory(payload catModels.Category) (catModels.Category, error) {
	name := strings.TrimSpace(payload.CategoryName)
	if name == "" {
		return catModels.Category{}, errors.New("category_name required")
	}

	// parent_category_id: если передали, должен быть > 0
	if payload.ParentCategoryID != nil && *payload.ParentCategoryID <= 0 {
		return catModels.Category{}, errors.New("parent_category_id must be > 0")
	}

	// is_active если не передали -> false по дефолту
	// если передали true -> true
	query := `
		INSERT INTO categories (category_name, is_active, parent_category_id)
		VALUES ($1, $2, $3)
		RETURNING category_id, category_name, is_active, created_at, parent_category_id
	`

	var created catModels.Category
	var parent sql.NullInt64

	err := database.DB.QueryRow(
		query,
		name,
		payload.IsActive,
		payload.ParentCategoryID, // nil -> NULL
	).Scan(
		&created.CategoryID,
		&created.CategoryName,
		&created.IsActive,
		&created.CreatedAt,
		&parent,
	)
	if err != nil {
		return catModels.Category{}, err // 23505/23503 обработаем в handler
	}

	if parent.Valid {
		v := parent.Int64
		created.ParentCategoryID = &v
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateCategoryFull(id int, payload catModels.Category) (catModels.Category, error) {
	if id <= 0 {
		return catModels.Category{}, errors.New("category_id must be > 0")
	}

	// запрет апдейта если категория используется (есть заявки/сделки)
	locked, err := categoryLocked(id)
	if err != nil {
		return catModels.Category{}, err
	}
	if locked {
		return catModels.Category{}, ErrCategoryLocked
	}

	name := strings.TrimSpace(payload.CategoryName)
	if name == "" {
		return catModels.Category{}, errors.New("category_name required")
	}
	if payload.ParentCategoryID != nil && *payload.ParentCategoryID <= 0 {
		return catModels.Category{}, errors.New("parent_category_id must be > 0")
	}

	q := `
		UPDATE categories
		SET category_name = $1,
		    is_active = $2,
		    parent_category_id = $3
		WHERE category_id = $4
		RETURNING category_id, category_name, is_active, created_at, parent_category_id
	`

	var saved catModels.Category
	var parent sql.NullInt64

	err = database.DB.QueryRow(q, name, payload.IsActive, payload.ParentCategoryID, id).Scan(
		&saved.CategoryID,
		&saved.CategoryName,
		&saved.IsActive,
		&saved.CreatedAt,
		&parent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return catModels.Category{}, ErrCategoryNotFound
	}
	if err != nil {
		return catModels.Category{}, err
	}

	if parent.Valid {
		v := parent.Int64
		saved.ParentCategoryID = &v
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateCategory(id int, patch map[string]any) (catModels.Category, error) {
	if id <= 0 {
		return catModels.Category{}, errors.New("category_id must be > 0")
	}

	// запрет PATCH если есть заявки/сделки
	locked, err := categoryLocked(id)
	if err != nil {
		return catModels.Category{}, err
	}
	if locked {
		return catModels.Category{}, ErrCategoryLocked
	}

	current, err := GetCategoryByID(id)
	if err != nil {
		return catModels.Category{}, err
	}

	if v, ok := patch["category_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return catModels.Category{}, errors.New("category_name must be string")
		}
		current.CategoryName = strings.TrimSpace(s)
	}

	if v, ok := patch["is_active"]; ok {
		b, ok := v.(bool)
		if !ok {
			return catModels.Category{}, errors.New("is_active must be boolean")
		}
		current.IsActive = b
	}

	if v, ok := patch["parent_category_id"]; ok {
		if v == nil {
			current.ParentCategoryID = nil
		} else {
			f, ok := v.(float64)
			if !ok {
				return catModels.Category{}, errors.New("parent_category_id must be number or null")
			}
			val := int64(f)
			if val <= 0 {
				return catModels.Category{}, errors.New("parent_category_id must be > 0")
			}
			current.ParentCategoryID = &val
		}
	}

	return UpdateCategoryFull(id, current)
}

// ----------------- DELETE -----------------

func DeleteCategory(id int) error {
	if id <= 0 {
		return errors.New("category_id must be > 0")
	}

	// существует ли категория
	var exists bool
	if err := database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM categories WHERE category_id = $1)`,
		id,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrCategoryNotFound
	}

	// запретить удаление, если есть заявки
	var used int
	if err := database.DB.QueryRow(
		`SELECT COUNT(*) FROM client_requests WHERE category_id = $1`,
		id,
	).Scan(&used); err != nil {
		return err
	}
	if used > 0 {
		return errors.New("category has related client_requests")
	}

	_, err := database.DB.Exec(`DELETE FROM categories WHERE category_id = $1`, id)
	return err
}
