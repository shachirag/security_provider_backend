package middlewares

import (
	middleware "security_provider_backend/dto/middleware"

	"github.com/gofiber/fiber/v2"
)

func Data(c *fiber.Ctx) error {
	_, err := middleware.SetMiddlewareData(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ResponseDto{
			Status:  false,
			Message: "Failed to set middleware data: " + err.Error(),
		})
	}

	return c.Next()
}

type ResponseDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
