package executor

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	executorModel "marketplace_of_services/models/executor"
	"marketplace_of_services/responses"
	executorService "marketplace_of_services/services/executor"
)

// ----------------- GET -----------------

func GetExecutorByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	ex, err := executorService.GetExecutorByID(id)
	if err != nil {
		if err == executorService.ErrExecutorNotFound {
			return responses.Error(c, 404, "executor not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, ex)
}

func GetExecutors(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	name := c.Query("name", "")
	email := c.Query("email", "")

	minRating, _ := strconv.ParseFloat(c.Query("min_rating", "0"), 64)
	maxRating, _ := strconv.ParseFloat(c.Query("max_rating", "0"), 64)

	items, total, err := executorService.GetExecutorsPaginated(page, limit, name, email, minRating, maxRating)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"items": items,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

// ----------------- POST -----------------

func CreateExecutor(c *fiber.Ctx) error {
	var payload executorModel.Executor
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	payload.ExecutorName = strings.TrimSpace(payload.ExecutorName)
	payload.Email = strings.TrimSpace(payload.Email)

	if payload.ExecutorName == "" {
		return responses.Error(c, 400, "executor_name is required")
	}
	if payload.Email == "" {
		return responses.Error(c, 400, "email is required")
	}
	if payload.ExecutorPassword == "" {
		return responses.Error(c, 400, "executor_password is required")
	}

	created, err := executorService.CreateExecutor(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return responses.Error(c, 409, "Profile with this email already exists")
			case "23502":
				return responses.Error(c, 400, "missing required fields")
			}
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateExecutorFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var payload executorModel.Executor
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	saved, err := executorService.UpdateExecutorFull(id, payload)
	if err != nil {
		if err == executorService.ErrExecutorNotFound {
			return responses.Error(c, 404, "executor not found")
		}
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return responses.Error(c, 409, "email already exists")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, saved)
}

// ----------------- PATCH -----------------

func UpdateExecutor(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	saved, err := executorService.UpdateExecutor(id, patch)
	if err != nil {
		if err == executorService.ErrExecutorNotFound {
			return responses.Error(c, 404, "executor not found")
		}
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return responses.Error(c, 409, "email already exists")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, saved)
}

// ----------------- DELETE -----------------

func DeleteExecutor(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	if err := executorService.DeleteExecutor(id); err != nil {
		if err == executorService.ErrExecutorNotFound {
			return responses.Error(c, 404, "executor not found")
		}
		if err == executorService.ErrExecutorHasActiveRelations {
			return responses.Error(c, 409, "executor has active deals/requests and cannot be deleted")
		}

		// FK запретил удаление (есть связанные записи)
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 409, "executor has related records and cannot be deleted")
		}

		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message": "executor deleted",
		"id":      id,
	})
}
