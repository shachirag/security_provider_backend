package stripedetailsHandler

import (
	"github.com/gofiber/fiber/v2"
)

func GuardReturn(c *fiber.Ctx) error {
	return c.Status(fiber.StatusAccepted).JSON(GuardReauthRes{
		Status:  true,
		Message: "Guard return successful",
	})
}
