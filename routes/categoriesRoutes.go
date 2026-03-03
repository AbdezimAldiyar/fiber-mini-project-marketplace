package routes

import (
	"github.com/gofiber/fiber/v2"

	catHandler "marketplace_of_services/handlers"
)

func CategoryRoutes(app *fiber.App) {

	categories := app.Group("/categories")

	categories.Get("/", catHandler.GetAllCategories)
	categories.Get("/:id", catHandler.GetCategoryByID)

	categories.Post("/", catHandler.CreateCategory)

	categories.Put("/:id", catHandler.UpdateCategoryFull)

	categories.Patch("/:id", catHandler.UpdateCategory)

	categories.Delete("/:id", catHandler.DeleteCategory)
}
