package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	catModels "marketplace_of_services/models"
	"marketplace_of_services/responses"
	catService "marketplace_of_services/services"
)

// ----------------- GET  -----------------
func GetAllCategories(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var active *bool
	if s := c.Query("active"); s != "" {
		v, err := strconv.ParseBool(s)
		if err != nil {
			return responses.Error(c, 400, "active must be true or false")
		}
		active = &v
	}

	items, err := catService.GetAllCategories(limit, offset, active)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"items": items,
		"page":  page,
		"limit": limit,
	})
}

// ----------------- GET -----------------
func GetCategoryByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	it, err := catService.GetCategoryByID(id)
	if err != nil {
		if err == catService.ErrCategoryNotFound {
			return responses.Error(c, 404, "category not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// ----------------- POST -----------------

func CreateCategory(c *fiber.Ctx) error {
	var payload catModels.Category
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрет системного поля id
	payload.CategoryID = 0

	created, err := catService.CreateCategory(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return responses.Error(c, 409, "category with this category_name already exists")
			}
			if pgErr.Code == "23503" {
				return responses.Error(c, 400, "parent_category_id does not exist")
			}
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateCategoryFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var payload catModels.Category
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрет менять id через body
	payload.CategoryID = 0

	updated, err := catService.UpdateCategoryFull(id, payload)
	if err != nil {
		if err == catService.ErrCategoryNotFound {
			return responses.Error(c, 404, "category not found")
		}
		if err == catService.ErrCategoryLocked {
			return responses.Error(c, 409, "category has related requests/deals and cannot be updated")
		}

		// FK/UNIQUE
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return responses.Error(c, 409, "category_name already exists")
			}
			if pgErr.Code == "23503" {
				return responses.Error(c, 400, "parent_category_id does not exist")
			}
		}

		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	forbidden := map[string]bool{
		"category_id": true,
		"created_at":  true,
	}
	for k := range patch {
		if forbidden[k] {
			return responses.Error(c, 400, k+" cannot be changed")
		}
	}

	updated, err := catService.UpdateCategory(id, patch)
	if err != nil {
		if err == catService.ErrCategoryNotFound {
			return responses.Error(c, 404, "category not found")
		}
		if err == catService.ErrCategoryLocked {
			return responses.Error(c, 409, "category has related requests/deals and cannot be updated")
		}

		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return responses.Error(c, 409, "category_name already exists")
			}
			if pgErr.Code == "23503" {
				return responses.Error(c, 400, "parent_category_id does not exist")
			}
		}

		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	err = catService.DeleteCategory(id)
	if err != nil {
		if err == catService.ErrCategoryNotFound {
			return responses.Error(c, 404, "category not found")
		}
		if err.Error() == "category is used in client_requests" {
			return responses.Error(c, 409, "category is used in client_requests and cannot be deleted")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message":     "category deleted",
		"category_id": id,
	})
}
