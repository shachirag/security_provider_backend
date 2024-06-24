package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get Notifications
// @Tags customer booking
// @Description Get Notifications
// @Produce json
// @Success 200 {object} commonApis.NotificationResData
// @Router /customer/bookings/get-notifications [get]
func GetAllNotifications(c *fiber.Ctx) error {

	var (
		notificationColl = database.GetCollection("notification")
	)

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"customerId": customerData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := notificationColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.NotificationResData{
			Status:  false,
			Message: "Failed to fetch notifications data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var notificationData []commonApis.GetNotificationRes
	for cursor.Next(ctx) {
		var notification entity.NotificationEntity
		if err := cursor.Decode(&notification); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.NotificationResData{
				Status:  false,
				Message: "Failed to decode notification data: " + err.Error(),
			})
		}

		notificationData = append(notificationData, commonApis.GetNotificationRes{
			Id:        notification.Id,
			Title:     notification.Title,
			Body:      notification.Body,
			Data:      notification.Data,
			CreatedAt: notification.CreatedAt,
			UpdatedAt: notification.UpdatedAt,
		})
	}

	if len(notificationData) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.NotificationResData{
			Status:  true,
			Message: "No Notification found.",
			Data:    []commonApis.GetNotificationRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.NotificationResData{
		Status:  true,
		Message: "Successfully fetched Notifications",
		Data:    notificationData,
	})
}
