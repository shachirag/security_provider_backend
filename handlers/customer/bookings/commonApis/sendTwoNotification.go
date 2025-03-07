package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Send Notification based on type
// @Description Sends notification based on the type: "Supervisor Summons" or "PANIC"
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param notification body commonApis.SendTwoNotificationReqDto true "Notification data"
// @Produce json
// @Success 200 {object} commonApis.SendTwoNotificationResDto
// @Router /customer/bookings/send-alerts [post]
func SendTwoTypeNotification(c *fiber.Ctx) error {
	var data commonApis.SendTwoNotificationReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.SendTwoNotificationResDto{
			Status:  false,
			Message: "Invalid request format",
		})
	}

	var booking entity.BookingEntity
	err := database.GetCollection("booking").FindOne(c.Context(), bson.M{"_id": data.BookingId}).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.SendTwoNotificationResDto{
			Status:  false,
			Message: "Error finding booking: " + err.Error(),
		})
	}

	var mainGuardInfoId primitive.ObjectID
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guard.Role == "leader" {
				mainGuardInfoId = guard.Id
				break
			}
		}
	}

	var mainGuard entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": mainGuardInfoId}).Decode(&mainGuard)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.SendTwoNotificationResDto{
			Status:  false,
			Message: "Error finding securityGuard: " + err.Error(),
		})
	}

	var title, body string
	notifType := ""

	switch data.NotificationType {
	case "supervisorSummons":
		title = "Supervisor Summons"
		body = "The Client Needs To See You"
		notifType = "supervisor-summons"

	case "panic":
		title = "PANIC Alert"
		body = "Client Is In Immediate Trouble!"
		notifType = "panic-alert"

	default:
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.SendTwoNotificationResDto{
			Status:  false,
			Message: "Invalid notification type",
		})
	}

	notifData := map[string]string{
		"type":        notifType,
		"bookingId":   booking.Id.Hex(),
		"bookingType": booking.Type,
	}

	if mainGuard.DeviceInfo.Token != "" || mainGuard.DeviceInfo.Type != "" {
		utils.SendNotificationToUser(mainGuard.DeviceInfo.Token, mainGuard.DeviceInfo.Type, title, body, notifData, mainGuardInfoId)
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.SendTwoNotificationResDto{
		Status:  true,
		Message: "Notification sent successfully",
	})
}
