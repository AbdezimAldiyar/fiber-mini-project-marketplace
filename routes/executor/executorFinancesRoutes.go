package executor

import (
	executor "marketplace_of_services/handlers/executor"

	"github.com/gofiber/fiber/v2"
)

func ExecutorFinancesRoutes(app *fiber.App) {

	finances := app.Group("/executors/finances")

	finances.Get("/", executor.GetAllExecutorFinances)
	finances.Get("/:finances_id", executor.GetExecutorFinancesByID)
	finances.Get("/:id", executor.GetExecutorFinancesByExecutorID)

	finances.Post("/", executor.CreateExecutorFinances)

	finances.Put("/:finances_id", executor.UpdateExecutorFinancesFull)

	finances.Patch("/:finances_id", executor.UpdateExecutorFinances)

	finances.Delete("/:finances_id", executor.DeleteExecutorFinances)

}
