package executor

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	models "marketplace_of_services/models/executor"
	"marketplace_of_services/responses"
	service "marketplace_of_services/services/executor"
)

var ErrNotFound = errors.New("not found")

// ----------------- GET -----------------

func GetExecutorPortfolioFull(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	filterType := c.Query("type", "")
	searchTitle := c.Query("q", "")

	items, err := service.GetExecutorPortfolioFull(page, limit, filterType, searchTitle)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(200), items)
}

// ----------------- GET -----------------

func GetExecutorPortfolioID(c *fiber.Ctx) error {

	portfolioID, err := strconv.Atoi(c.Params("portfolio_id"))
	if err != nil || portfolioID <= 0 {
		return responses.Error(c, 400, "invalid portfolio id")
	}

	item, err := service.GetExecutorPortfolioID(portfolioID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return responses.Error(c, 404, "portfolio not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(200), item)
}

// ----------------- POST -----------------

func CreateExecutorPortfolio(c *fiber.Ctx) error {
	var input models.ExecutorPortfolio
	if err := c.BodyParser(&input); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	if input.ExecutorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	created, err := service.CreateExecutorPortfolio(input.ExecutorID, input)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------

func UpdateExecutorPortfolioFull(c *fiber.Ctx) error {
	portfolioID, err := strconv.Atoi(c.Params("portfolio_id"))
	if err != nil || portfolioID <= 0 {
		return responses.Error(c, 400, "invalid portfolio id")
	}

	var payload models.ExecutorPortfolio
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	if payload.PortfolioType == "" {
		return responses.Error(c, 400, "portfolio_type is required")
	}

	updated, err := service.UpdateExecutorPortfolioFull(portfolioID, payload)
	if err != nil {
		if err == service.ErrNotFound {
			return responses.Error(c, 404, "executor portfolio not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateExecutorPortfolio(c *fiber.Ctx) error {

	portfolioID, err := strconv.Atoi(c.Params("portfolio_id"))
	if err != nil || portfolioID <= 0 {
		return responses.Error(c, 400, "invalid portfolio id")
	}

	var patchData map[string]any
	if err := c.BodyParser(&patchData); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	forbiddenFields := map[string]bool{
		"portfolio_id": true,
		"executor_id":  true,
		"created_at":   true,
	}

	for fieldName := range patchData {
		if forbiddenFields[fieldName] {
			return responses.Error(c, 400, fieldName+" cannot be changed")
		}
	}

	updatedPortfolio, err := service.UpdateExecutorPortfolio(portfolioID, patchData)
	if err != nil {
		if err == service.ErrNotFound {
			return responses.Error(c, 404, "portfolio not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updatedPortfolio)
}

// ----------------- DELETE -----------------

func DeleteExecutorPortfolio(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("portfolio_id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	portfolioID, err := strconv.Atoi(c.Params("portfolio_id"))
	if err != nil || portfolioID <= 0 {
		return responses.Error(c, 400, "invalid portfolio id")
	}

	if err := service.DeleteExecutorPortfolio(executorID, portfolioID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return responses.Error(c, 404, "portfolio not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(200), fiber.Map{"message": "deleted"})
}
