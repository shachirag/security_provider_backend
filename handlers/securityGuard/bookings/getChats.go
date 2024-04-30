package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch chat
// @Description Fetch cbhat
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingId query string true "booking ID"
// @Param type query string true "type - Customer or Admin"
// @Produce json
// @Success 200 {object} guardBookings.ChatRes
// @Router /guard/bookings/get-chats [get]
func FetchChats(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	messageType := c.Query("type")

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.ChatRes{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusOK).JSON(guardBookings.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: guardBookings.ChatData{
					Messages: []guardBookings.Messages{},
				},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.ChatRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var update bson.M

	switch messageType {
	case "Customer":
		if booking.Chat.CustomerGuardChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(guardBookings.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: guardBookings.ChatData{
					Messages: []guardBookings.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.customerGuardChatRoom.guardTotalUnreadMessages":       0,
				"chat.customerGuardChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	case "Admin":
		if booking.Chat.CustomerAdminChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(guardBookings.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: guardBookings.ChatData{
					Messages: []guardBookings.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.guardAdminChatRoom.guardTotalUnreadMessages":       0,
				"chat.guardAdminChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"elem.sendTo.role": "guard"},
		},
	}

	upsert := true

	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": bookingObjID}, update, &options.UpdateOptions{
		ArrayFilters: &arrayFilters,
		Upsert:       &upsert,
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.ChatRes{
			Status:  false,
			Message: "Failed to update from MongoDB: " + err.Error(),
		})
	}

	var messages []guardBookings.Messages

	switch messageType {
	case "Customer":
		messages = ConvertCustomerGuardMessagesToBookingsMessages(booking.Chat.CustomerGuardChatRoom.Messages)
	case "Admin":
		messages = ConvertGuardAdminMessagesToBookingsMessages(booking.Chat.GuardAdminChatRoom.Messages)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	chatRes := guardBookings.ChatData{
		Messages:                 messages,
		GuardTotalUnreadMessages: 0,
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.ChatRes{
		Status:  true,
		Message: "Chats Fetched Successfully",
		Data:    chatRes,
	})
}

func ConvertCustomerGuardMessagesToBookingsMessages(messages []entity.CustomerGuardChatRoomMessages) []guardBookings.Messages {
	var convertedMessages []guardBookings.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "guard" {
			status = "viewed"
		}
		convertedMessage := guardBookings.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: guardBookings.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: guardBookings.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}

func ConvertGuardAdminMessagesToBookingsMessages(messages []entity.GuardAdminChatRoomMessages) []guardBookings.Messages {
	var convertedMessages []guardBookings.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "guard" {
			status = "viewed"
		}
		convertedMessage := guardBookings.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: guardBookings.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: guardBookings.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}
