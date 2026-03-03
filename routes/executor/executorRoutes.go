package executor

import (
	executor "marketplace_of_services/handlers/executor"

	"github.com/gofiber/fiber/v2"
)

func ExecutorRoutes(app *fiber.App) {

	executors := app.Group("/executors")

	executors.Get("/", executor.GetExecutors)
	executors.Get("/:id", executor.GetExecutorByID)

	executors.Post("/", executor.CreateExecutor)

	executors.Put("/:id", executor.UpdateExecutorFull)

	executors.Patch("/:id", executor.UpdateExecutor)

	executors.Delete("/:id", executor.DeleteExecutor)

}
