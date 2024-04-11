package websocket

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func WebsocketSendMessage(c *fiber.Ctx) error {
	fmt.Println(c)
	userId := c.Query("userId")
	fmt.Println(userId)
	fmt.Println(c.GetReqHeaders())
	// bytes, _ := json.Marshal(&c)
	// fmt.Println(string(bytes))
	// fmt.Println(c)
	// fmt.Println(string(c.Request().Body()))
	return c.SendStatus(fiber.StatusOK)
}
