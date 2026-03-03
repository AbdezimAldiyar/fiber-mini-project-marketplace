package client

import (
	clientHandler "marketplace_of_services/handlers/client"

	"github.com/gofiber/fiber/v2"
)

func ClientProfileRoutes(app *fiber.App) {

	client := app.Group("/clients/profiles")

	client.Get("/", clientHandler.GetAllClientProfiles)
	client.Get("/:id", clientHandler.GetClientProfileByClientID)
	client.Get(":profile_id", clientHandler.GetClientProfileByID)

	client.Post("/", clientHandler.CreateClientProfile)

	client.Put(":profile_id", clientHandler.UpdateClientProfileFull)

	client.Patch(":profile_id", clientHandler.UpdateClientProfile)

	client.Delete(":profile_id", clientHandler.DeleteClientProfile)
}
