package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Verify timer OTP
// @Description Verify timer OTP
// @Tags guard bookings
// @Accept application/json
// @Param guard body guardBookings.VerifyTimerOtpForBookingReqDto true "Verify 4 digit OTP"
// @Produce json
// @Success 200 {object} guardBookings.VerifyTimerOtpForBookingResDto
// @Router /guard/bookings/verify-timer-otp [post]
func VerifyTimerOtpForBooking(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.VerifyTimerOtpForBookingReqDto
		booking     entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
				Status:  false,
				Message: "No OTP Found",
			})
		}

		return c.Status(500).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	timerOtp := ""
	if booking.Assist != nil {
		timerOtp = booking.Assist.TimerOtp
	}

	if data.EnteredOTP != timerOtp {
		return c.Status(200).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"assist.status":        "active",
			"assist.paymentStatus": "pending",
			"assist.timerOtp":      "",
		},
		"$push": bson.M{
			"assist.timer": bson.M{
				"$each": []entity.Timer{
					{
						StartTime: time.Now().UTC(),
					},
				},
			},
		},
	}

	_, err = bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to update status: " + err.Error(),
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, false, false, true)

	return c.Status(200).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
