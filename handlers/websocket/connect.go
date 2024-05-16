package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"
	middlewares "security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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
		return c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	webconnection := entity.WebsocketConnectionEntity{
		Id:           primitive.NewObjectID(),
		ConnectionId: connData.ConnectionID,
		RoleId:       data.ID,
		Role:         data.Role,
	}

	collection := database.GetCollection("websocketConnection")

	if data.Role == "customer" || data.Role == "guard" {
		filter := bson.M{"role": data.Role, "roleId": data.ID}
		update := bson.M{
			"$set": bson.M{
				"connectionId": connData.ConnectionID,
			},
		}

		result := collection.FindOne(ctx, filter)
		if result.Err() != nil {
			if result.Err() == mongo.ErrNoDocuments {
				_, err = collection.InsertOne(ctx, webconnection)
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).SendString("failed")
				}
			} else {
				return c.Status(fiber.StatusInternalServerError).SendString("failed")
			}
		} else {
			_, err = collection.UpdateOne(ctx, filter, update)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("failed")
			}
		}
	} else if data.Role == "admin" {
		_, err = collection.InsertOne(ctx, webconnection)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("failed")
		}
	}

	return c.Status(fiber.StatusOK).SendString("success")
}

// package websocket

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"security_provider_backend/database"
// 	"security_provider_backend/entity"
// 	middlewares "security_provider_backend/middlewares"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// type ConnectionData struct {
// 	ConnectionID string `json:"connectionId"`
// 	Token        string `json:"token"`
// }

// var ctx = context.Background()

// func WebsocketConnect(c *fiber.Ctx) error {

// 	var connData ConnectionData
// 	if err := json.Unmarshal(c.Body(), &connData); err != nil {
// 		return err
// 	}

// 	fmt.Println(string(c.Request().Body()))

// 	token := connData.Token
// 	data, err := middlewares.SetWebSocketMiddlewareData(token)
// 	if err != nil {
// 		c.Status(fiber.StatusInternalServerError).SendString("failed")
// 	}

// 	webconnection := entity.WebsocketConnectionEntity{
// 		Id:           primitive.NewObjectID(),
// 		ConnectionId: connData.ConnectionID,
// 		RoleId:       data.ID,
// 		Role:         data.Role,
// 	}

// 	_, err = database.GetCollection("websocketConnection").InsertOne(ctx, webconnection)
// 	if err != nil {
// 		c.Status(fiber.StatusInternalServerError).SendString("failed")
// 	}

// 	return c.Status(fiber.StatusOK).SendString("success")
// }
