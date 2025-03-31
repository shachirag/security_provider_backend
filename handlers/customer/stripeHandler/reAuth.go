package stripedetailsHandler

import (
	"github.com/gofiber/fiber/v2"
)

func GuardReauth(c *fiber.Ctx) error {
	return c.Status(fiber.StatusAccepted).JSON(GuardReauthRes{
		Status:  true,
		Message: "Guard reauthentication successful",
	})
}

type GuardReauthRes struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
