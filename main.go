package main

import (
	"marketplace_of_services/database"
	Routes "marketplace_of_services/routes"
	clientRoutes "marketplace_of_services/routes/client"
	executorRoutes "marketplace_of_services/routes/executor"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {

	database.Connect()

	app := fiber.New()

	app.Use(logger.New()) // логирование всех запросов

	Routes.DealRoutes(app)
	Routes.CategoryRoutes(app)

	executorRoutes.ExecutorFinancesRoutes(app)
	executorRoutes.ExecutorProfileRoutes(app)
	executorRoutes.ExecutorPortfolioRoutes(app)
	executorRoutes.ExecutorOfferRoutes(app)
	executorRoutes.ExecutorRoutes(app)

	clientRoutes.ClientFinancesRoutes(app)
	clientRoutes.ClientRequestsRoutes(app)
	clientRoutes.ClientProfileRoutes(app)
	clientRoutes.ClientRoutes(app)
	app.Listen(":3000")

}
