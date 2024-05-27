package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch booking status
// @Description Fetch booking status
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} commonApis.CheckBookinStatusRes
// @Router /customer/bookings/get-booking-status [get]
func CheckBookingStatus(c *fiber.Ctx) error {

	customerData := middleware.GetMiddlewareData(c)

	var bookingFilter = bson.M{
		"customerId": customerData.Id,
		"status":     "ongoing",
	}

	count, err := database.GetCollection("booking").CountDocuments(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "failed to fetch bookings",
		})
	}

	if count > 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
			Status:           true,
			Message:          "Booking is ongoing for this customer",
			IsOngoingBooking: true,
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
		Status:           true,
		Message:          "No Ongoing Booking",
		IsOngoingBooking: false,
	})
}
