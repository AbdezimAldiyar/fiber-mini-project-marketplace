package client

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	clientModel "marketplace_of_services/models/client"
	"marketplace_of_services/responses"
	clientService "marketplace_of_services/services/client"
)

// ----------------- GET -----------------

func GetClientByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	cl, err := clientService.GetClientByID(id)
	if err != nil {
		if err == clientService.ErrClientNotFound {
			return responses.Error(c, 404, "client not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, cl)
}

func GetClients(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	name := c.Query("name", "")
	email := c.Query("email", "")

	minRating, _ := strconv.ParseFloat(c.Query("min_rating", "0"), 64)
	maxRating, _ := strconv.ParseFloat(c.Query("max_rating", "0"), 64)

	items, total, err := clientService.GetClientFull(page, limit, name, email, minRating, maxRating)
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

func CreateClient(c *fiber.Ctx) error {
	var payload clientModel.Client
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	payload.ClientName = strings.TrimSpace(payload.ClientName)
	payload.Email = strings.TrimSpace(payload.Email)

	if payload.ClientName == "" {
		return responses.Error(c, 400, "client_name is required")
	}
	if payload.Email == "" {
		return responses.Error(c, 400, "email is required")
	}
	if payload.ClientPassword == "" {
		return responses.Error(c, 400, "client_password is required")
	}

	created, err := clientService.CreateClient(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return responses.Error(c, 409, "email already exists")
			case "23502":
				return responses.Error(c, 400, "missing required fields")
			}
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateClientFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var payload clientModel.Client
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	saved, err := clientService.UpdateClientFull(id, payload)
	if err != nil {
		if err == clientService.ErrClientNotFound {
			return responses.Error(c, 404, "client not found")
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

func UpdateClient(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	saved, err := clientService.UpdateClient(id, patch)
	if err != nil {
		if err == clientService.ErrClientNotFound {
			return responses.Error(c, 404, "client not found")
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

func DeleteClient(c *fiber.Ctx) error {
	clientID, err := strconv.Atoi(c.Params("id"))
	if err != nil || clientID <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	err = clientService.DeleteClient(clientID)
	if err != nil {
		if err == clientService.ErrClientNotFound {
			return responses.Error(c, 404, "client not found")
		}

		// запрещаем удаление если есть любые связанные записи (requests/finances/profile/deals и т.д.)
		if err == clientService.ErrClientHasAnyRelations {
			return responses.Error(c, 409, "client has related records and cannot be deleted")
		}

		// на случай если сработал FK в БД
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 409, "client has related records and cannot be deleted")
		}

		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message": "client deleted",
		"id":      clientID,
	})
}
