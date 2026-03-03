package executor

import (
	"github.com/gofiber/fiber/v2"

	executor "marketplace_of_services/handlers/executor"
)

func ExecutorOfferRoutes(app *fiber.App) {

	offers := app.Group("/executors/offers")

	offers.Get("/", executor.GetExecutorOffersFull)
	offers.Get("/:offer_id", executor.GetExecutorOfferByID)

	offers.Post("/", executor.CreateExecutorOffer)

	offers.Put("/:offer_id", executor.UpdateExecutorOfferFull)

	offers.Patch("/:offer_id", executor.UpdateExecutorOffer)

	offers.Delete("/:offer_id", executor.DeleteExecutorOffer)
}
