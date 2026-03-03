package routes

import (
	handlers "marketplace_of_services/handlers"

	"github.com/gofiber/fiber/v2"
)

func DealRoutes(app *fiber.App) {
	deals := app.Group("/deals")

	deals.Get("/", handlers.GetDeals)
	deals.Get("/:id", handlers.GetDealByID)

	deals.Post("/", handlers.CreateDeal)
	deals.Put("/:id", handlers.UpdateDealFull)
	deals.Patch("/:id", handlers.UpdateDeal)
	deals.Delete("/:id", handlers.DeleteDeal)

	app.Get("/executors/:id/deals", handlers.GetDealsByExecutorID)
	app.Get("/requests/:id/deals", handlers.GetDealsByRequestID)
}
