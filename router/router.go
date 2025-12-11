package router

import (
	"go_blog/config"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/rs/zerolog/log"
)

func Init(config *config.Config) *fiber.App {

	app := fiber.New(fiber.Config{
		IdleTimeout:  10 * time.Second,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	app.Use(cors.New(
		cors.Config{
			AllowOrigins: "*",
		},
	))

	validator := validator.New()

	db, err := config.ConnectionPostgres()

	if err != nil {
		log.Error().Err(err).Msg("Error connecting to database")
	}

	api := app.Group("/api")

	// check api run
	api.Group("/check", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "server is running",
		})
	})

	// Auth Router
	AuthRouter(api, db.DB, validator, config)

	// Category Router
	CategoryRouter(api, db.DB, validator, config)

	// Post Router
	PostRouter(api, db.DB, validator, config)

	// Upload Image Router
	UploadImageRouter(api, config)

	// Generated News Content Router
	GeneratedNewsContentRouter(api, config, validator)

	return app

}
