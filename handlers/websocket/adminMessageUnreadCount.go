package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	middlewares "security_provider_backend/middlewares"
	"security_provider_backend/utils/websocket"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

type AdminUnreadCountResponse struct {
	AdminTotalUnreadCount          int32 `json:"adminTotalUnreadCount"`
	AdminTotalUnreadLocationsCount int32 `json:"adminTotalUnreadLocationsCount"`
}

func AdminMessageUnreadCounts(c *fiber.Ctx) error {

	var connData ConnectionData
	if err := json.Unmarshal(c.Body(), &connData); err != nil {
		return err
	}

	fmt.Println(string(c.Request().Body()))

	token := connData.Token
	adminData, err := middlewares.SetWebSocketMiddlewareData(token)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed")
	}
	fmt.Println(string(c.Request().Body()))

	var bookingColl = database.GetCollection("booking")

	filter := bson.M{}

	cursor, err := bookingColl.Find(ctx, filter)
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
			totalAdminUnreadLocations += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
		}
	}

	if err := cursor.Err(); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("cursor error while iterating through bookings")
	}

	response := AdminUnreadCountResponse{
		AdminTotalUnreadCount:          totalAdminUnreadMessages,
		AdminTotalUnreadLocationsCount: totalAdminUnreadLocations,
	}

	websocket.SendWebsocketAdminCountData(adminData.ID, response)

	return c.Status(fiber.StatusOK).SendString("Success")
}
