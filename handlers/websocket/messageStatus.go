package websocket

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func WebsocketMessageStatus(c *fiber.Ctx) error {
	fmt.Println(string(c.Request().Body()))
	return c.Status(fiber.StatusOK).SendString("success")
}
