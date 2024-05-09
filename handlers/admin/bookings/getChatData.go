package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AdminUnreadCountResponse struct {
	AdminTotalUnreadCount          int32 `json:"adminTotalUnreadCount"`
	AdminTotalUnreadLocationsCount int32 `json:"adminTotalUnreadLocationsCount"`
}

// admin message unread count
// websocket booking send to customerAdmin-both  and guard Admin-both    done

// @Summary Fetch chat
// @Description Fetch cbhat
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingId query string true "booking ID"
// @Param type query string true "type"
// @Produce json
// @Success 200 {object} bookings.ChatRes
// @Router /admin/bookings/get-chats [get]
func FetchChats(c *fiber.Ctx) error {

	adminData := middleware.GetMiddlewareData(c)

	var booking entity.BookingEntity

	messageType := c.Query("type")

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.ChatRes{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			chatRes := bookings.ChatData{
				Messages:                 []bookings.Messages{},
				AdminTotalUnreadMessages: 0,
			}
			return c.Status(fiber.StatusOK).JSON(bookings.ChatRes{
				Status:  true,
				Message: "No chat found",
				Data:    chatRes,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.ChatRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var update bson.M

	switch messageType {
	case "Guard":
		if booking.Chat.GuardAdminChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(bookings.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: bookings.ChatData{
					Messages: []bookings.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.guardAdminChatRoom.adminTotalUnreadMessages":       0,
				"chat.guardAdminChatRoom.adminTotalUnreadLocations":      0,
				"chat.guardAdminChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	case "Customer":
		if booking.Chat.CustomerAdminChatRoom == nil {
			return c.Status(fiber.StatusOK).JSON(bookings.ChatRes{
				Status:  true,
				Message: "No Chat Found",
				Data: bookings.ChatData{
					Messages: []bookings.Messages{},
				},
			})
		}
		update = bson.M{
			"$set": bson.M{
				"chat.customerAdminChatRoom.adminTotalUnreadMessages":       0,
				"chat.customerAdminChatRoom.messages.$[elem].sendTo.status": "viewed",
			},
		}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(bookings.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"elem.sendTo.role": "admin"},
		},
	}

	upsert := true

	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": bookingObjID}, update, &options.UpdateOptions{
		ArrayFilters: &arrayFilters,
		Upsert:       &upsert,
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.ChatRes{
			Status:  false,
			Message: "Failed to update from MongoDB: " + err.Error(),
		})
	}

	var messages []bookings.Messages

	switch messageType {
	case "Guard":
		messages = ConvertGuardAdminMessagesToBookingsMessages(booking.Chat.GuardAdminChatRoom.Messages)
	case "Customer":
		messages = ConvertCustomerAdminMessagesToBookingsMessages(booking.Chat.CustomerAdminChatRoom.Messages)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(bookings.ChatRes{
			Status:  false,
			Message: "Invalid message type",
		})
	}

	chatRes := bookings.ChatData{
		Messages:                 messages,
		AdminTotalUnreadMessages: 0,
	}

	filter := bson.M{}

	cursor, err := database.GetCollection("booking").Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("failed to find bookings")
	}
	defer cursor.Close(ctx)

	var totalAdminUnreadMessages int32
	var totalAdminUnreadLocations int32

	for cursor.Next(ctx) {
		var bookingData entity.BookingEntity
		if err := cursor.Decode(&bookingData); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("failed to decode booking data")
		}

		if bookingData.Chat.CustomerAdminChatRoom != nil {
			totalAdminUnreadMessages += bookingData.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.CustomerAdminChatRoom.AdminPendingMessaegs
		}
		if bookingData.Chat.GuardAdminChatRoom != nil {
			totalAdminUnreadMessages += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.GuardAdminChatRoom.AdminPendingMessaegs
			totalAdminUnreadLocations += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations + bookingData.Chat.GuardAdminChatRoom.AdminTotalPendingLocations
		}
	}

	if err := cursor.Err(); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("cursor error while iterating through bookings")
	}

	response := AdminUnreadCountResponse{
		AdminTotalUnreadCount:          totalAdminUnreadMessages,
		AdminTotalUnreadLocationsCount: totalAdminUnreadLocations,
	}

	switch messageType {
	case "Guard":
		websocket.SendWebsocketBookingData(bookingObjID, true, true, false)
	case "Customer":
		websocket.SendWebsocketBookingData(bookingObjID, true, false, true)
	}

	websocket.SendWebsocketAdminCountData(adminData.Id, response)

	return c.Status(fiber.StatusOK).JSON(bookings.ChatRes{
		Status:  true,
		Message: "Chats Fetched Successfully",
		Data:    chatRes,
	})
}

func ConvertGuardAdminMessagesToBookingsMessages(messages []entity.GuardAdminChatRoomMessages) []bookings.Messages {
	var convertedMessages []bookings.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "admin" {
			status = "viewed"
		}
		convertedMessage := bookings.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: bookings.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: bookings.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}

func ConvertCustomerAdminMessagesToBookingsMessages(messages []entity.CustomerAdminChatRoomMessages) []bookings.Messages {
	var convertedMessages []bookings.Messages
	for _, message := range messages {
		status := message.SendTo.Status
		if message.SendTo.Role == "admin" {
			status = "viewed"
		}
		convertedMessage := bookings.Messages{
			Id:        message.Id,
			Type:      message.Type,
			Message:   message.Message,
			CreatedAt: message.CreatedAt,
			SendBy: bookings.SendBy{
				Id:   message.SendBy.Id,
				Role: message.SendBy.Role,
			},
			SendTo: bookings.SendTo{
				Id:     message.SendTo.Id,
				Role:   message.SendTo.Role,
				Status: status,
			},
		}
		convertedMessages = append(convertedMessages, convertedMessage)
	}
	return convertedMessages
}
