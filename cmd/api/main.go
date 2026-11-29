package main

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/database"
	"inventaris-lab/internal/response"
	"inventaris-lab/internal/router"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			var fe *fiber.Error
			if errors.As(err, &fe) {
				return response.Fail(c, fe.Code, fe.Message)
			}
			log.Println("ERROR:", err) // detail hanya di log server
			return response.Fail(c, 500, "Terjadi kesalahan pada server")
		},
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	router.Setup(app, db, cfg)
	log.Fatal(app.Listen(":" + cfg.Port))
}
