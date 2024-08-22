package commonApis

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Genrate Timer Otp
// @Description Genrate Timer Otp
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} guardBookings.GenrateOtpResDto
// @Router /customer/bookings/generate-timer-otp [get]
func GenerateTimerOtp(c *fiber.Ctx) error {

	customerData := middleware.GetMiddlewareData(c)

	otp := utils.Generate4DigitOtp()

	filter := bson.M{
		"customerId": customerData.Id,
		"status":     "ongoing",
	}

	var booking entity.BookingEntity
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(guardBookings.GenrateOtpResDto{
			Status:  false,
			Message: "Failed to get booking",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"assist.timerOtp": otp,
		},
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(guardBookings.GenrateOtpResDto{
			Status:  false,
			Message: "Failed to update booking",
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, false, true, false)

	return c.Status(fiber.StatusOK).JSON(guardBookings.GenrateOtpResDto{
		Status:  true,
		Message: "Success",
		Otp:     otp,
	})
}
