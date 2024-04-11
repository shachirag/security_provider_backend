package websocket

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func WebsocketConnect(c *fiber.Ctx) error {
	fmt.Println(c.GetReqHeaders())
	fmt.Println(string(c.Request().Body()))
	fmt.Println(c.Get("Sec-WebSocket-Key"))
	return c.SendStatus(fiber.StatusOK)
}
