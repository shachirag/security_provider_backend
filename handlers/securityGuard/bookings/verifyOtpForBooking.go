package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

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
		otpData     entity.BookingEntity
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
		"status":                          "ongoing",
		"guardVechileInformation.guardId": guardData.Id,
	}

	err = bookingColl.FindOne(ctx, filter).Decode(&otpData)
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

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(guardBookings.VerifyOtpForBookingResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	return c.Status(200).JSON(guardBookings.VerifyOtpForBookingResDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
