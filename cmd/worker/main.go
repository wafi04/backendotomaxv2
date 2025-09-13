package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/wafi04/backendotomaxv2/modules/product/repositories"
	"github.com/wafi04/backendotomaxv2/modules/product/services"
	"github.com/wafi04/backendotomaxv2/modules/providers/integrations/digiflazz"
	"github.com/wafi04/backendotomaxv2/pkg/config"
	"github.com/wafi04/backendotomaxv2/pkg/config/database"
)

func main() {

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("env not found")
	}
	db, err := database.NewDatabaseConnection(&cfg.Database)
	if err != nil {
		fmt.Printf("failed to get connection database")
	}
	defer db.Close()
	digiService := digiflazz.NewDigiflazzService(digiflazz.DigiConfig{
		DigiKey:      cfg.Digiflazz.DigiKey,
		DigiUsername: cfg.Digiflazz.DigiUsername,
	})
	digiSyncService := repositories.NewSyncProducts(
		digiService,
		db.SqlDB,
	)

	syncService := services.NewSyncProductsService(digiSyncService)
	syncService.StartBackgroundSync(
		30*time.Minute,
		services.SyncStrategyConcurrent,
	)

	app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, Branchname, Branchcode",
		// ExposeHeaders:    "Content-Length,Set-Cookie",
		AllowCredentials: true,
	}))

	app.Listen(":9000")
}
