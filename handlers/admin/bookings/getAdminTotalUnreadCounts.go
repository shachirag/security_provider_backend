package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// pending messages convert to received    done
// booking socket data send to all    done

// @Summary Get admin counts
// @Tags admin bookings
// @Description Get admin counts
// @Produce json
// @Success 200 {object} bookings.CountResDto
// @Router /admin/bookings/get-total-unread-counts [get]
func GetAdminTotalUnreadCounts(c *fiber.Ctx) error {

	var bookingColl = database.GetCollection("booking")

	filter := bson.M{}

	cursor, err := bookingColl.Find(ctx, filter)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.CountResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var totalAdminUnreadMessages int32
	var totalAdminUnreadLocations int32

	bookingIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var bookingData entity.BookingEntity
		if err := cursor.Decode(&bookingData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		if bookingData.Chat.CustomerAdminChatRoom != nil || bookingData.Chat.GuardAdminChatRoom != nil {
			if bookingData.Chat.CustomerAdminChatRoom != nil {
				totalAdminUnreadMessages += bookingData.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.CustomerAdminChatRoom.AdminPendingMessaegs
			}
			if bookingData.Chat.GuardAdminChatRoom != nil {
				totalAdminUnreadMessages += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.GuardAdminChatRoom.AdminPendingMessaegs
				totalAdminUnreadLocations += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations + bookingData.Chat.GuardAdminChatRoom.AdminTotalPendingLocations
			}
			bookingIds = append(bookingIds, bookingData.Id)
		}
	}

	if err := cursor.Err(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
			Status:  false,
			Message: "Cursor error while iterating through bookings: " + err.Error(),
		})
	}

	if len(bookingIds) > 0 {
		update := bson.M{
			"$set": bson.M{
				"chat.guardAdminChatRoom.messages.$[elem].status":    "received",
				"chat.customerAdminChatRoom.messages.$[elem].status": "received",
				// "chat.customerGuardChatRoom.messages.$[elem].status": "received",
			},
		}
		arrayFilters := options.ArrayFilters{
			Filters: []interface{}{
				bson.M{"elem.status": "pending"},
			},
		}
		opts := options.UpdateOptions{
			ArrayFilters: &arrayFilters,
		}

		_, err = bookingColl.UpdateMany(ctx, bson.M{"_id": bson.M{"$in": bookingIds}}, update, &opts)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
				Status:  false,
				Message: "Failed to update message status: " + err.Error(),
			})
		}
	}

	response := bookings.CountResDto{
		Status:  true,
		Message: "Admin total unread counts fetched successfully",
		CountRes: bookings.CountRes{
			AdminTotalUnreadCount:          totalAdminUnreadMessages,
			AdminTotalUnreadLocationsCount: totalAdminUnreadLocations,
		},
	}

	for _, bookingID := range bookingIds {
		websocket.SendWebsocketBookingData(bookingID, true, true, true)
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
