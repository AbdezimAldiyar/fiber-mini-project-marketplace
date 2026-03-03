package executor

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	execModels "marketplace_of_services/models/executor"
	"marketplace_of_services/responses"
	execService "marketplace_of_services/services/executor"
)

// ----------------- GET -----------------

func GetExecutorProfileByExecutorID(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	profile, err := execService.GetExecutorProfileByExecutorID(executorID)
	if err != nil {
		if err == execService.ErrExecutorProfileNotFound {
			return responses.Error(c, 404, "executor profile not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, profile)
}

// ----------------- GET -----------------

func GetAllExecutorProfiles(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	status := c.Query("status", "")
	country := c.Query("country", "")

	minExp, _ := strconv.Atoi(c.Query("min_exp", "0"))
	maxExp, _ := strconv.Atoi(c.Query("max_exp", "0"))

	var verifiedPtr *bool
	if s := c.Query("verified", ""); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			return responses.Error(c, 400, "verified must be true/false")
		}
		verifiedPtr = &b
	}

	items, total, err := execService.GetExecutorProfilesPaginated(page, limit, status, verifiedPtr, minExp, maxExp, country)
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

func CreateExecutorProfile(c *fiber.Ctx) error {
	var payload execModels.ExecutorProfile
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := execService.CreateExecutorProfile(payload)
	if err != nil {

		var pgErr *pq.Error
		if errors.As(err, &pgErr) {

			// У исполнителя может быть только один профиль
			if pgErr.Code == "23505" &&
				pgErr.Constraint == "uq_executor_profile_executor_id" {

				return responses.Error(
					c,
					409,
					"executor already has a profile. Only one profile per executor is allowed",
				)
			}
		}

		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateExecutorProfileFull(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	var payload execModels.ExecutorProfile
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// защита от подмены
	payload.ProfileID = 0
	payload.ExecutorID = 0

	saved, err := execService.UpdateExecutorProfileFull(executorID, payload)
	if err != nil {
		if err == execService.ErrExecutorProfileNotFound {
			return responses.Error(c, 404, "executor profile not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, saved)
}

// ----------------- PATCH -----------------

func UpdateExecutorProfile(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := execService.UpdateExecutorProfile(executorID, patch)
	if err != nil {
		if err == execService.ErrExecutorProfileNotFound {
			return responses.Error(c, 404, "executor profile not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteExecutorProfile(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	if err := execService.DeleteExecutorProfile(executorID); err != nil {
		if err == execService.ErrExecutorProfileNotFound {
			return responses.Error(c, 404, "executor profile not found")
		}
		if err == execService.ErrExecutorProfileDeleteForbidden {
			return responses.Error(c, 409, "executor profile cannot be deleted")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message": "deleted",
	})
}
