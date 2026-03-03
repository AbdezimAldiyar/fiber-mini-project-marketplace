package executor

import (
	executor "marketplace_of_services/handlers/executor"

	"github.com/gofiber/fiber/v2"
)

func ExecutorProfileRoutes(app *fiber.App) {

	executors := app.Group("/executors/profile")

	executors.Get("/", executor.GetAllExecutorProfiles)
	executors.Get("/:id", executor.GetExecutorProfileByExecutorID)

	executors.Post("/", executor.CreateExecutorProfile)

	executors.Put("/:id", executor.UpdateExecutorProfileFull)

	executors.Patch("/:id", executor.UpdateExecutorProfile)

	executors.Delete("/:id", executor.DeleteExecutorProfile)
}
