package websocket

import (
	"context"
	"encoding/json"
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ConnData struct {
	ConnectionID string `json:"connectionId"`
}

var ctx = context.Background()

func WebsocketConnect(c *fiber.Ctx) error {

	var connData ConnData
	if err := json.Unmarshal(c.Body(), &connData); err != nil {
		return err
	}

	// fmt.Println(connData.ConnectionID)
	// fmt.Println(string(c.Request().Body()))
	data := middleware.GetMiddlewareData(c)

	webconnection := entity.WebsocketConnectionEntity{
		Id:           primitive.NewObjectID(),
		ConnectionId: connData.ConnectionID,
		RoleId:       data.Id,
		Role:         data.Role,
	}

	_, err := database.GetCollection("websocketConnection").InsertOne(ctx, webconnection)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	return c.Status(fiber.StatusOK).SendString("success")
}
