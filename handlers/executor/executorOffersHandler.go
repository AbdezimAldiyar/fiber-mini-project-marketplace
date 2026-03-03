package executor

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	execModels "marketplace_of_services/models/executor"
	"marketplace_of_services/responses"
	execOfferService "marketplace_of_services/services/executor"
)

// ----------------- GET -----------------

func GetExecutorOffersFull(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	items, err := execOfferService.GetExecutorOffersFull(page, limit)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, items)
}

// ----------------- GET -----------------

func GetExecutorOfferByID(c *fiber.Ctx) error {
	offerID, err := strconv.ParseInt(c.Params("offer_id"), 10, 64)
	if err != nil || offerID <= 0 {
		return responses.Error(c, 400, "invalid offer_id")
	}

	item, err := execOfferService.GetExecutorOfferByID(offerID)
	if err != nil {
		if errors.Is(err, execOfferService.ErrExecutorOfferNotFound) {
			return responses.Error(c, 404, "executor offer not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, item)
}

// ----------------- POST -----------------

func CreateExecutorOffer(c *fiber.Ctx) error {
	var payload execModels.ExecutorOffer
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	created, err := execOfferService.CreateExecutorOffer(payload)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateExecutorOfferFull(c *fiber.Ctx) error {
	offerID, err := strconv.ParseInt(c.Params("offer_id"), 10, 64)
	if err != nil || offerID <= 0 {
		return responses.Error(c, 400, "invalid offer_id")
	}

	var payload execModels.ExecutorOffer
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	payload.OfferID = 0
	payload.RequestID = 0
	payload.ExecutorID = 0

	updated, err := execOfferService.UpdateExecutorOfferFull(offerID, payload)
	if err != nil {
		if errors.Is(err, execOfferService.ErrExecutorOfferNotFound) {
			return responses.Error(c, 404, "executor offer not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateExecutorOffer(c *fiber.Ctx) error {
	offerID, err := strconv.ParseInt(c.Params("offer_id"), 10, 64)
	if err != nil || offerID <= 0 {
		return responses.Error(c, 400, "invalid offer_id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	updated, err := execOfferService.UpdateExecutorOffer(offerID, patch)
	if err != nil {
		if errors.Is(err, execOfferService.ErrExecutorOfferNotFound) {
			return responses.Error(c, 404, "executor offer not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteExecutorOffer(c *fiber.Ctx) error {
	offerID, err := strconv.ParseInt(c.Params("offer_id"), 10, 64)
	if err != nil || offerID <= 0 {
		return responses.Error(c, 400, "invalid offer_id")
	}

	if err := execOfferService.DeleteExecutorOffer(offerID); err != nil {
		if errors.Is(err, execOfferService.ErrExecutorOfferNotFound) {
			return responses.Error(c, 404, "executor offer not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{"message": "deleted"})
}
