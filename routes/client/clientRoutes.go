package client

import (
	"github.com/gofiber/fiber/v2"

	clientHandler "marketplace_of_services/handlers/client"
)

func ClientRoutes(app *fiber.App) {
	client := app.Group("/clients")

	client.Get("/", clientHandler.GetClients)
	client.Get("/:id", clientHandler.GetClientByID)

	client.Post("/", clientHandler.CreateClient)

	client.Put("/:id", clientHandler.UpdateClientFull)

	client.Patch("/:id", clientHandler.UpdateClient)

	client.Delete("/:id", clientHandler.DeleteClient)
}
