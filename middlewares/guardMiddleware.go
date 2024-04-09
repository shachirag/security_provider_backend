package middlewares

import (
	guardMiddleware "security_provider_backend/dto/securityGuard/middleware"

	"github.com/gofiber/fiber/v2"
)

func GuardData(c *fiber.Ctx) error {
	_, err := guardMiddleware.SetGuardMiddlewareData(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ResponseDto{
			Status:  false,
			Message: "Failed to set guard middleware data: " + err.Error(),
		})
	}

	return c.Next()
}
