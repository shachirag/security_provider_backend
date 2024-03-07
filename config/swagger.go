package config

import (
	// _ "security_provider_backend/docs"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func AddSwaggerRoutes(app *fiber.App) {
	app.Get("/docs/*", swagger.HandlerDefault)
}
