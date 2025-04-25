
package websocket

import (
	"encoding/json"
	"security_provider_backend/database"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

type DisConnData struct {
	ConnectionID string `json:"connectionId"`
}

func WebsocketDisconnect(c *fiber.Ctx) error {

	var disConnData DisConnData
	if err := json.Unmarshal(c.Body(), &disConnData); err != nil {
		return err
	}

	filter := bson.M{
		"connectionId": disConnData.ConnectionID,
	}

	_, err := database.GetCollection("websocketConnection").DeleteOne(ctx, filter)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	return c.Status(fiber.StatusOK).SendString("success")
}
