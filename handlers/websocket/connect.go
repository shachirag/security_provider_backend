package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"
	middlewares "security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ConnectionData struct {
	ConnectionID string `json:"connectionId"`
	Token        string `json:"token"`
}

var ctx = context.Background()

func WebsocketConnect(c *fiber.Ctx) error {

	var connData ConnectionData
	if err := json.Unmarshal(c.Body(), &connData); err != nil {
		return err
	}

	fmt.Println(string(c.Request().Body()))

	token := connData.Token
	data, err := middlewares.SetWebSocketMiddlewareData(token)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	webconnection := entity.WebsocketConnectionEntity{
		Id:           primitive.NewObjectID(),
		ConnectionId: connData.ConnectionID,
		RoleId:       data.ID,
		Role:         data.Role,
	}

	_, err = database.GetCollection("websocketConnection").InsertOne(ctx, webconnection)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	return c.Status(fiber.StatusOK).SendString("success")
}
