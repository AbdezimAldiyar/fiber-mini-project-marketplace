package client

import (
	clientHandler "marketplace_of_services/handlers/client"

	"github.com/gofiber/fiber/v2"
)

func ClientFinancesRoutes(app fiber.Router) {

	client := app.Group("/clients/finances")

	client.Get("/", clientHandler.GetAllClientFinances)
	client.Get("/:finance_id", clientHandler.GetClientFinancesByID)
	client.Get("/:id", clientHandler.GetClientFinancesByClientID)

	client.Post("/", clientHandler.CreateClientFinances)

	client.Put("/:finance_id", clientHandler.UpdateClientFinancesFull)

	client.Patch("/:finance_id", clientHandler.UpdateClientFinances)

	client.Delete("/:finance_id", clientHandler.DeleteClientFinances)

}
