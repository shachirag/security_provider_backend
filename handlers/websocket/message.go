package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func WebsocketMessage(c *fiber.Ctx) error {

	var messageConnectionData websockets.SendMessageClientToServer
	if err := json.Unmarshal(c.Body(), &messageConnectionData); err != nil {
		return err
	}
	fmt.Println(string(c.Request().Body()))
	filter := bson.M{
		"_id": messageConnectionData.Body.Payload.BookingId,
	}

	fmt.Println(messageConnectionData.Body.Payload.BookingId)

	var bookingData entity.BookingWebSocketSubEntity

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&bookingData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("fi")
	}
	fmt.Println(messageConnectionData.Body.Payload.ChatRoomType)
	switch messageConnectionData.Body.Payload.ChatRoomType {

	case "guardAdminChatRoom":

		fmt.Println(messageConnectionData.Body.Payload.ChatRoomType)

		bookingData = appendMessageToguardAdminChatRoom(messageConnectionData)
	case "customerAdminChatRoom":
		bookingData = appendMessageToCustomerAdminChatRoom(messageConnectionData)
	case "customerGuardChatRoom":
		bookingData = appendMessageToCustomerGuardChatRoom(messageConnectionData)

	default:
		return c.Status(fiber.StatusBadRequest).SendString("unrecognized chat room type")
	}

	bookingUpdate := bson.M{
		"$set": bookingData,
	}
	// abc, err := json.Marshal(filter)
	fmt.Println(bookingUpdate)
	updateResult, err := database.GetCollection("booking").UpdateOne(ctx, filter, bookingUpdate)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	if updateResult.ModifiedCount == 0 {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}

	return c.Status(fiber.StatusOK).SendString("success")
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

func getConnectionStatus(senderID primitive.ObjectID) string {
	var connection entity.WebsocketConnectionEntity
	err := database.GetCollection("websocketConnection").FindOne(ctx, bson.M{"roleId": senderID}).Decode(&connection)
	if err != nil {
		return "pending"
	}
	return "received"
}

func appendMessageToCustomerGuardChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
	newMessage := entity.CustomerGuardChatRoomMessagesChatSubEntity{
		Id:        primitive.NewObjectID(),
		Type:      messageData.Body.Payload.MessageType,
		CreatedAt: time.Now().UTC(),
		Message:   messageData.Body.Payload.Message,
		SendBy: entity.SendByChatSubEntity{
			Id:   messageData.Body.Payload.SendBy.Id,
			Role: messageData.Body.Payload.SendBy.Role,
		},
		SendTo: entity.SendToChatSubEntity{
			Id:     messageData.Body.Payload.SendTo.Id,
			Role:   messageData.Body.Payload.SendTo.Role,
			Status: getConnectionStatus(messageData.Body.Payload.SendBy.Id),
		},
	}

	return entity.BookingWebSocketSubEntity{
		Chat: entity.ChatSubEntity{
			CustomerGuardChatRoom: &entity.CustomerGuardChatRoomChatSubEntity{
				Messages: []entity.CustomerGuardChatRoomMessagesChatSubEntity{newMessage},
			},
		},
	}
}

func appendMessageToCustomerAdminChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
	newMessage := entity.CustomerAdminChatRoomMessagesChatSubEntity{
		Id:        primitive.NewObjectID(),
		Type:      messageData.Body.Payload.MessageType,
		CreatedAt: time.Now().UTC(),
		Message:   messageData.Body.Payload.Message,
		SendBy: entity.SendByChatSubEntity{
			Id:   messageData.Body.Payload.SendBy.Id,
			Role: messageData.Body.Payload.SendBy.Role,
		},
		SendTo: entity.SendToChatSubEntity{
			Id:     messageData.Body.Payload.SendTo.Id,
			Role:   messageData.Body.Payload.SendTo.Role,
			Status: getConnectionStatus(messageData.Body.Payload.SendBy.Id),
		},
	}

	return entity.BookingWebSocketSubEntity{
		Chat: entity.ChatSubEntity{
			CustomerAdminChatRoom: &entity.CustomerAdminChatRoomChatSubEntity{
				Messages: []entity.CustomerAdminChatRoomMessagesChatSubEntity{newMessage},
			},
		},
	}
}

func appendMessageToguardAdminChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
	fmt.Println(messageData.Body.Payload.Message)
	newMessage := entity.GuardAdminChatRoomMessagesChatSubEntity{
		Id:        primitive.NewObjectID(),
		Type:      messageData.Body.Payload.MessageType,
		CreatedAt: time.Now().UTC(),
		Message:   messageData.Body.Payload.Message,
		SendBy: entity.SendByChatSubEntity{
			Id:   messageData.Body.Payload.SendBy.Id,
			Role: messageData.Body.Payload.SendBy.Role,
		},
		SendTo: entity.SendToChatSubEntity{
			Id:     messageData.Body.Payload.SendTo.Id,
			Role:   messageData.Body.Payload.SendTo.Role,
			Status: getConnectionStatus(messageData.Body.Payload.SendBy.Id),
		},
	}

	return entity.BookingWebSocketSubEntity{
		Chat: entity.ChatSubEntity{
			GuardAdminChatRoom: &entity.GuardAdminChatRoomChatSubEntity{
				Messages: []entity.GuardAdminChatRoomMessagesChatSubEntity{newMessage},
			},
		},
	}
}
