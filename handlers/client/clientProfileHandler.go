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

func GetClientProfileByID(c *fiber.Ctx) error {
	profileID, err := strconv.Atoi(c.Params("profile_id"))
	if err != nil || profileID <= 0 {
		return responses.Error(c, 400, "invalid profile id")
	}

	it, err := clientService.GetClientProfileByID(profileID)
	if err != nil {
		if err == clientService.ErrClientProfileNotFound {
			return responses.Error(c, 404, "client profile not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// GET /clients/:id/profile
func GetClientProfileByClientID(c *fiber.Ctx) error {
	clientID, err := strconv.Atoi(c.Params("id"))
	if err != nil || clientID <= 0 {
		return responses.Error(c, 400, "invalid client id")
	}

	it, err := clientService.GetClientProfileByClientID(clientID)
	if err != nil {
		if err == clientService.ErrClientProfileNotFound {
			return responses.Error(c, 404, "client profile not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// GET /client-profiles?page=1&limit=10
func GetAllClientProfiles(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	items, total, err := clientService.GetAllClientProfiles(page, limit)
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

func CreateClientProfile(c *fiber.Ctx) error {
	var payload clientModels.ClientProfile

	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// client_id обязателен
	if payload.ClientID <= 0 {
		return responses.Error(c, 400, "client_id is required")
	}

	// игнорируем системные поля если пользователь их передал
	payload.ClientStatus = ""
	payload.ClientVerified = false
	payload.ClientCancelledReqs = 0
	payload.ClientArchivedDeals = 0
	payload.ClientLastDealAt = nil

	created, err := clientService.CreateClientProfile(payload)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------
// PUT /client-profiles/:profile_id
func UpdateClientProfileFull(c *fiber.Ctx) error {
	profileID, err := strconv.Atoi(c.Params("profile_id"))
	if err != nil || profileID <= 0 {
		return responses.Error(c, 400, "invalid profile id")
	}

	var payload clientModels.ClientProfile
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрещаем менять статистику
	payload.ClientProfileID = 0
	payload.ClientID = 0
	payload.ClientCancelledReqs = 0
	payload.ClientArchivedDeals = 0
	payload.ClientLastDealAt = nil

	saved, err := clientService.UpdateClientProfileFull(profileID, payload)
	if err != nil {
		if err == clientService.ErrClientProfileNotFound {
			return responses.Error(c, 404, "client profile not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, saved)
}

// ----------------- PATCH -----------------
// PATCH /client-profiles/:profile_id
func UpdateClientProfile(c *fiber.Ctx) error {
	profileID, err := strconv.Atoi(c.Params("profile_id"))
	if err != nil || profileID <= 0 {
		return responses.Error(c, 400, "invalid profile id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	saved, err := clientService.UpdateClientProfile(profileID, patch)
	if err != nil {
		if err == clientService.ErrClientProfileNotFound {
			return responses.Error(c, 404, "client profile not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, saved)
}

// ----------------- DELETE -----------------

func DeleteClientProfile(c *fiber.Ctx) error {
	profileID, err := strconv.Atoi(c.Params("profile_id"))
	if err != nil || profileID <= 0 {
		return responses.Error(c, 400, "invalid profile id")
	}

	err = clientService.DeleteClientProfile(profileID)
	if err != nil {

		if err == clientService.ErrClientProfileNotFound {
			return responses.Error(c, 404, "client profile not found")
		}

		if err == clientService.ErrClientHasAnyRelations {
			return responses.Error(c, 409, "client has related records and cannot delete profile")
		}

		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return responses.Error(c, 409, "client has related records and cannot delete profile")
		}

		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message":    "client profile deleted",
		"profile_id": profileID,
	})
}
