package websocket

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func WebsocketMessageStatus(c *fiber.Ctx) error {

	var (
		data websockets.SendMessageStatusClientToServer
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("failed to parse body")
	}

	senderRole, err := checkConnectionStatus(data.Body.Payload.SendToId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("connection not found")
	}

	filter := bson.M{
		"_id": data.Body.Payload.BookingId,
	}

	updateStatusField := ""

	switch data.Body.Payload.ChatRoomType {
	case "guardAdminChatRoom":
		updateStatusField = "chat.guardAdminChatRoom.messages.$[elem].status"
	case "customerAdminChatRoom":
		updateStatusField = "chat.customerAdminChatRoom.messages.$[elem].status"
	case "customerGuardChatRoom":
		updateStatusField = "chat.customerGuardChatRoom.messages.$[elem].status"
	default:
		return c.Status(fiber.StatusBadRequest).SendString("unrecognized chat room type")
	}

	update := bson.M{
		"$set": bson.M{
			updateStatusField: data.Body.Payload.Status,
		},
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"elem.id": data.Body.Payload.MessageId, "elem.sendTo.id": data.Body.Payload.SendToId},
		},
	}

	opts := options.UpdateOptions{
		ArrayFilters: &arrayFilters,
	}

	updateResult, err := database.GetCollection("booking").UpdateOne(ctx, filter, update, &opts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
	}

	if updateResult.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
	}

	if senderRole != "" {
		err = decrementUnreadMessageCount(data.Body.Payload.SendToId, senderRole, data.Body.Payload.ChatRoomType)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("failed to decrement unread message count")
		}
	}

	return c.Status(fiber.StatusOK).SendString("message status updated successfully")
}

func decrementUnreadMessageCount(sendToId primitive.ObjectID, role string, chatRoomType string) error {
	var updateField string
	switch role {
	case "admin":
		if chatRoomType == "guardAdminChatRoom" {
			updateField = "chat.guardAdminChatRoom.adminTotalUnreadMessages"
		} else if chatRoomType == "customerAdminChatRoom" {
			updateField = "chat.customerAdminChatRoom.adminTotalUnreadMessages"
		} else {
			return fmt.Errorf("unknown chat room type")
		}
	case "securityGuard":
		if chatRoomType == "guardAdminChatRoom" {
			updateField = "chat.guardAdminChatRoom.guardTotalUnreadMessages"
		} else if chatRoomType == "customerGuardChatRoom" {
			updateField = "chat.customerGuardChatRoom.guardTotalUnreadMessages"
		} else {
			return fmt.Errorf("unknown chat room type")
		}
	case "customer":
		if chatRoomType == "customerGuardChatRoom" {
			updateField = "chat.customerGuardChatRoom.customerTotalUnreadMessages"
		} else if chatRoomType == "customerAdminChatRoom" {
			updateField = "chat.customerAdminChatRoom.customerTotalUnreadMessages"
		} else {
			return fmt.Errorf("unknown chat room type")
		}
	default:
		return fmt.Errorf("unknown role")
	}

	filter := bson.M{"_id": sendToId}
	update := bson.M{"$inc": bson.M{updateField: -1}}

	_, err := database.GetCollection("booking").UpdateOne(ctx, filter, update)
	return err
}

func checkConnectionStatus(senderID primitive.ObjectID) (string, error) {
	var connection entity.WebsocketConnectionEntity
	err := database.GetCollection("websocketConnection").FindOne(ctx, bson.M{"roleId": senderID}).Decode(&connection)
	if err != nil {
		return "", fmt.Errorf("sender has no active connection")
	}
	return connection.Role, nil
}
