package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get Notifications
// @Tags guard bookings
// @Description Get Notifications
// @Produce json
// @Success 200 {object} guardBookings.NotificationResData
// @Router /guard/bookings/get-notifications [get]
func GetAllNotifications(c *fiber.Ctx) error {

	var (
		notificationColl = database.GetCollection("notification")
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"customerId": guardData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := notificationColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.NotificationResData{
			Status:  false,
			Message: "Failed to fetch notifications data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var notificationData []guardBookings.GetNotificationRes
	for cursor.Next(ctx) {
		var notification entity.NotificationEntity
		if err := cursor.Decode(&notification); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.NotificationResData{
				Status:  false,
				Message: "Failed to decode notification data: " + err.Error(),
			})
		}

		notificationData = append(notificationData, guardBookings.GetNotificationRes{
			Id:        notification.Id,
			Title:     notification.Title,
			Body:      notification.Body,
			Data:      notification.Data,
			CreatedAt: notification.CreatedAt,
			UpdatedAt: notification.UpdatedAt,
		})
	}

	if len(notificationData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.NotificationResData{
			Status:  true,
			Message: "No Notification found.",
			Data:    []guardBookings.GetNotificationRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.NotificationResData{
		Status:  true,
		Message: "Successfully fetched Notifications",
		Data:    notificationData,
	})
}
