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
func GetAllClientRequests(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	items, err := clientService.GetAllClientRequests(limit, offset)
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

func GetClientRequestByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	it, err := clientService.GetClientRequestByID(id)
	if err != nil {
		if err.Error() == "not found" {
			return responses.Error(c, 404, "client request not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// ----------------- CREATE -----------------

func CreateClientRequest(c *fiber.Ctx) error {
	var payload clientModels.ClientRequest
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := clientService.CreateClientRequest(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 400, "client_id or category_id does not exist")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateClientRequestFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var payload clientModels.ClientRequest
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := clientService.UpdateClientRequestFull(id, payload)
	if err != nil {
		if err.Error() == "not found" {
			return responses.Error(c, 404, "client request not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateClientRequest(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрет менять системные поля
	forbidden := map[string]bool{
		"request_id":  true,
		"client_id":   true,
		"category_id": true,
		"status":      true,
		"created_at":  true,
	}
	for k := range patch {
		if forbidden[k] {
			return responses.Error(c, 400, k+" cannot be changed")
		}
	}

	updated, err := clientService.UpdateClientRequest(id, patch)
	if err != nil {
		if err.Error() == "not found" {
			return responses.Error(c, 404, "client request not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteClientRequest(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	err = clientService.DeleteClientRequest(id)
	if err != nil {
		if err.Error() == "not found" {
			return responses.Error(c, 404, "client request not found")
		}
		if err.Error() == "request has related deals" {
			return responses.Error(c, 409, "request has related deals and cannot be deleted")
		}

		// на случай FK
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 409, "request has related records and cannot be deleted")
		}

		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message":    "client request deleted",
		"request_id": id,
	})
}
