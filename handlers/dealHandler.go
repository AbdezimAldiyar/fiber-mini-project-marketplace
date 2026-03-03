package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	"marketplace_of_services/models"
	"marketplace_of_services/responses"
	"marketplace_of_services/services"
)

// ----------------- GET -----------------

func GetDealByID(c *fiber.Ctx) error {
	dealID, err := strconv.Atoi(c.Params("id"))
	if err != nil || dealID <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	deal, err := services.GetDealByID(dealID)
	if err != nil {
		if err == services.ErrDealNotFound {
			return responses.Error(c, 404, "deal not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, deal)
}

// ----------------- GET -----------------

func GetDeals(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	status := c.Query("status", "")

	executorID, _ := strconv.Atoi(c.Query("executor_id", "0"))
	requestID, _ := strconv.Atoi(c.Query("request_id", "0"))

	minPrice, _ := strconv.ParseFloat(c.Query("min_price", "0"), 64)
	maxPrice, _ := strconv.ParseFloat(c.Query("max_price", "0"), 64)

	items, total, err := services.GetDealsPaginated(page, limit, status, executorID, requestID, minPrice, maxPrice)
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

// ----------------- GET -----------------

func GetDealsByExecutorID(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	items, err := services.GetDealsByExecutorID(executorID)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, items)
}

// ----------------- GET -----------------

func GetDealsByRequestID(c *fiber.Ctx) error {
	requestID, err := strconv.Atoi(c.Params("id"))
	if err != nil || requestID <= 0 {
		return responses.Error(c, 400, "invalid request id")
	}

	items, err := services.GetDealsByRequestID(requestID)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, items)
}

// ----------------- POST -----------------

func CreateDeal(c *fiber.Ctx) error {
	var newDeal models.Deal

	if err := c.BodyParser(&newDeal); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	if newDeal.RequestID <= 0 || newDeal.ExecutorID <= 0 {
		return responses.Error(c, 400, "request_id and executor_id must be > 0")
	}

	if newDeal.Status == "" {
		newDeal.Status = "active"
	}

	createdDeal, err := services.CreateDeal(newDeal)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return responses.Error(c, 409, "deal with thid request_id already exists")
			}
			if pgErr.Code == "23503" {
				return responses.Error(c, 400, "request_id or executor_id does not exist")
			}
			if pgErr.Code == "23502" {
				return responses.Error(c, 400, "missing required fields")
			}
		}
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdDeal)
}

// ----------------- PUT -----------------

func UpdateDealFull(c *fiber.Ctx) error {
	dealID, err := strconv.Atoi(c.Params("id"))
	if err != nil || dealID <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var updatedDeal models.Deal
	if err := c.BodyParser(&updatedDeal); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	resultDeal, err := services.UpdateDealFull(dealID, updatedDeal)
	if err != nil {
		if err == services.ErrDealNotFound {
			return responses.Error(c, 404, "deal not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, resultDeal)
}

// ----------------- PATCH -----------------

func UpdateDeal(c *fiber.Ctx) error {
	dealID, err := strconv.Atoi(c.Params("id"))
	if err != nil || dealID <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var payload map[string]interface{}
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updatedDeal, err := services.UpdateDeal(dealID, payload)
	if err != nil {
		if err == services.ErrDealNotFound {
			return responses.Error(c, 404, "deal not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updatedDeal)
}

// ----------------- DELETE -----------------

func DeleteDeal(c *fiber.Ctx) error {
	dealID, err := strconv.Atoi(c.Params("id"))
	if err != nil || dealID <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	if err := services.DeleteDeal(dealID); err != nil {
		if err == services.ErrDealNotFound {
			return responses.Error(c, 404, "deal not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message": "deal deleted",
		"id":      dealID,
	})
}
