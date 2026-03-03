package client

import (
	"github.com/gofiber/fiber/v2"

	clientHandler "marketplace_of_services/handlers/client"
)

// Роуты для client_requests
func ClientRequestsRoutes(app *fiber.App) {
	client := app.Group("/clients/requests")

	client.Get("/", clientHandler.GetAllClientRequests)
	client.Get("/:id", clientHandler.GetClientRequestByID)

	client.Post("/", clientHandler.CreateClientRequest)

	client.Put("/:id", clientHandler.UpdateClientRequestFull)

	client.Patch("/:id", clientHandler.UpdateClientRequest)

	client.Delete("/:id", clientHandler.DeleteClientRequest)
}
