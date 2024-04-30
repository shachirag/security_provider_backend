package commonApis

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/commonApis"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch chat
// @Description Fetch cbhat
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingId query string true "booking ID"
// @Param type query string true "type - Guard or Admin"
// @Produce json
// @Success 200 {object} commonApis.ChatRes
// @Router /customer/bookings/get-chats [get]
func FetchChats(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	messageType := c.Query("type")

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.ChatRes{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusOK).JSON(commonApis.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: commonApis.ChatData{
					Messages: []commonApis.Messages{},
				},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.ChatRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var update bson.M

	switch messageType {
	case "Guard":
		if booking.Chat.CustomerGuardChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(commonApis.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: commonApis.ChatData{
					Messages: []commonApis.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.guardAdminChatRoom.customerTotalUnreadMessages":    0,
				"chat.guardAdminChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	case "Admin":
		if booking.Chat.CustomerAdminChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(commonApis.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: commonApis.ChatData{
					Messages: []commonApis.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.customerAdminChatRoom.customerTotalUnreadMessages":    0,
				"chat.customerAdminChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"elem.sendTo.role": "customer"},
		},
	}

	upsert := true

	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": bookingObjID}, update, &options.UpdateOptions{
		ArrayFilters: &arrayFilters,
		Upsert:       &upsert,
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.ChatRes{
			Status:  false,
			Message: "Failed to update from MongoDB: " + err.Error(),
		})
	}

	var messages []commonApis.Messages

	switch messageType {
	case "Guard":
		messages = ConvertCustomerGuardMessagesToBookingsMessages(booking.Chat.CustomerGuardChatRoom.Messages)
	case "Admin":
		messages = ConvertCustomerAdminMessagesToBookingsMessages(booking.Chat.CustomerAdminChatRoom.Messages)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	chatRes := commonApis.ChatData{
		Messages:                    messages,
		CustomerTotalUnreadMessages: 0,
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.ChatRes{
		Status:  true,
		Message: "Chats Fetched Successfully",
		Data:    chatRes,
	})
}

func ConvertCustomerGuardMessagesToBookingsMessages(messages []entity.CustomerGuardChatRoomMessages) []commonApis.Messages {
	var convertedMessages []commonApis.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "customer" {
			status = "viewed"
		}
		convertedMessage := commonApis.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: commonApis.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: commonApis.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}

func ConvertCustomerAdminMessagesToBookingsMessages(messages []entity.CustomerAdminChatRoomMessages) []commonApis.Messages {
	var convertedMessages []commonApis.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "customer" {
			status = "viewed"
		}
		convertedMessage := commonApis.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: commonApis.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: commonApis.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}
