package executor

import (
	"github.com/gofiber/fiber/v2"

	executor "marketplace_of_services/handlers/executor"
)

func ExecutorPortfolioRoutes(app *fiber.App) {

	executors := app.Group("/executors/portfolio")

	executors.Get("/", executor.GetExecutorPortfolioFull)
	executors.Get("/:portfolio_id", executor.GetExecutorPortfolioID)

	executors.Put("/:portfolio_id", executor.UpdateExecutorPortfolioFull)

	executors.Post("/", executor.CreateExecutorPortfolio)

	executors.Patch("/:portfolio_id", executor.UpdateExecutorPortfolio)

	executors.Delete("/:portfolio_id", executor.DeleteExecutorPortfolio)
}
