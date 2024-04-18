package websocket

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func WebsocketMessage(c *fiber.Ctx) error {
	fmt.Println(string(c.Request().Body()))
	return c.Status(fiber.StatusOK).SendString("abcde")
	// send message -  client to server
	// model
	// customer - admin - admin connection
	// - datbase insert - status - pending, recieved
	// - unread client count
	// status update single message  - client to server
	// status - read -status, unread down
	// customer to admin message 
	//model
}


// message event server to client
// model message - model
