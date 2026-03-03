package client

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	clientModels "marketplace_of_services/models/client"
	"marketplace_of_services/responses"
	clientService "marketplace_of_services/services/client"
)

// ----------------- GET -----------------

func GetAllClientFinances(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	var filters clientModels.ClientFinancesFilters

	if s := c.Query("client_id"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 {
			return responses.Error(c, 400, "client_id must be integer > 0")
		}
		filters.ClientID = &v
	}

	filters.Currency = c.Query("currency")

	items, total, err := clientService.GetAllClientFinances(page, limit, filters)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ----------------- GET -----------------

func GetClientFinancesByID(c *fiber.Ctx) error {
	financeID, err := strconv.Atoi(c.Params("finance_id"))
	if err != nil || financeID <= 0 {
		return responses.Error(c, 400, "invalid finance_id")
	}

	it, err := clientService.GetClientFinancesByID(financeID)
	if err != nil {
		if err == clientService.ErrClientFinancesNotFound {
			return responses.Error(c, 404, "client finances not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// ----------------- GET -----------------

func GetClientFinancesByClientID(c *fiber.Ctx) error {
	clientID, err := strconv.Atoi(c.Params("id"))
	if err != nil || clientID <= 0 {
		return responses.Error(c, 400, "invalid client id")
	}

	it, err := clientService.GetClientFinancesByClientID(clientID)
	if err != nil {
		if err == clientService.ErrClientFinancesNotFound {
			return responses.Error(c, 404, "client finances not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// ----------------- POST -----------------

func CreateClientFinances(c *fiber.Ctx) error {
	var payload clientModels.ClientFinances
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := clientService.CreateClientFinances(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return responses.Error(c, 400, "client does not exist")
			case "23505":
				return responses.Error(c, 409, "finances for this client_id already exists")
			case "23502":
				return responses.Error(c, 400, "missing required fields")
			}
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateClientFinancesFull(c *fiber.Ctx) error {
	financeID, err := strconv.Atoi(c.Params("finance_id"))
	if err != nil || financeID <= 0 {
		return responses.Error(c, 400, "invalid finance id")
	}

	var payload clientModels.ClientFinances
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	payload.Balance = 0
	payload.TotalPaid = 0
	payload.TotalRefunded = 0
	payload.ClientID = 0
	payload.FinanceID = 0
	payload.PaymentToken = ""

	updated, err := clientService.UpdateClientFinancesFull(financeID, payload)
	if err != nil {
		if err == clientService.ErrClientFinancesNotFound {
			return responses.Error(c, 404, "client finances not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateClientFinances(c *fiber.Ctx) error {
	financeID, err := strconv.Atoi(c.Params("finance_id"))
	if err != nil || financeID <= 0 {
		return responses.Error(c, 400, "invalid finance id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := clientService.UpdateClientFinances(financeID, patch)
	if err != nil {
		if err == clientService.ErrClientFinancesNotFound {
			return responses.Error(c, 404, "client finances not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteClientFinances(c *fiber.Ctx) error {
	financeID, err := strconv.Atoi(c.Params("finance_id"))
	if err != nil || financeID <= 0 {
		return responses.Error(c, 400, "invalid finance_id")
	}

	err = clientService.DeleteClientFinances(financeID)
	if err != nil {
		if err == clientService.ErrClientFinancesNotFound {
			return responses.Error(c, 404, "client finances not found")
		}
		if err == clientService.ErrCannotDeleteFinances {
			return responses.Error(c, 409, "cannot delete, there are funds or unpaid amounts")
		}
		// если FK вдруг сработает
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 409, "client finances has related records and cannot be deleted")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message":    "client finances deleted",
		"finance_id": financeID,
	})
}
