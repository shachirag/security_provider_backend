package guardBookingHandler

import (
	"fmt"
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

// @Summary Verify customer OTP
// @Description Verify the entered 6 digit OTP
// @Tags guard bookings
// @Accept application/json
// @Param guard body guardBookings.VerifyOtpForBookingReqDto true "Verify 4 digit OTP"
// @Produce json
// @Success 200 {object} guardBookings.VerifyOtpForBookingResDto
// @Router /guard/bookings/verify-otp-for-booking [post]
func VerifyOtpForBooking(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.VerifyOtpForBookingReqDto
		booking     entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardBookings.VerifyOtpForBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(guardBookings.VerifyOtpForBookingResDto{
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
	}

	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(guardBookings.VerifyOtpForBookingResDto{
				Status:  false,
				Message: "No OTP Found",
			})
		}

		return c.Status(500).JSON(guardBookings.VerifyOtpForBookingResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	isNormalGuardSendSocket := false
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guard.Role == "normal" && guardData.Id == guard.Id {
				isNormalGuardSendSocket = true
				break
			}
		}
	}

	if data.EnteredOTP != booking.Otp {
		return c.Status(400).JSON(guardBookings.VerifyOtpForBookingResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"ongoingStatus": "On the Location",
			"updatedAt":     time.Now().UTC(),
		},
	}

	if booking.Type == "Onsite Protection" || booking.Type == "Entourage" {
		timerMain := entity.BookingTimerMain{
			StartTime: time.Now().UTC(),
			Status:    "started",
			// TotalAllotedHoursInHrs:            8,
			IsCustomerGivePermissionToEndTrip: false,
		}
		update["$set"].(bson.M)["bookingTimerMain"] = timerMain
	}

	_, err = bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to update status: " + err.Error(),
		})
	}

	fmt.Println("isNormalGuardSendSocket",isNormalGuardSendSocket)
	websocket.SendWebsocketBookingData(booking.Id, true, true, true, false, false, isNormalGuardSendSocket, true)

	return c.Status(200).JSON(guardBookings.VerifyOtpForBookingResDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
