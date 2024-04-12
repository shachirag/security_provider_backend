package websocket

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func WebsocketConnect(c *fiber.Ctx) error {
	fmt.Println(string(c.Request().Body()))
	return c.Status(fiber.StatusOK).SendString("abcd")
}
