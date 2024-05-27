package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"

	"security_provider_backend/entity"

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

	var bookings []entity.BookingEntity
	var bookingFilter = bson.M{
		"customerId": customerData.Id,
		"status":     "ongoing",
	}

	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		ongoingStatus := bookings[0].OngoingStatus
		return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
			Status:           true,
			Message:          "Booking is ongoing for this customer",
			IsOngoingBooking: true,
			OngoingStatus:    ongoingStatus,
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
		Status:           true,
		Message:          "No Ongoing Booking",
		IsOngoingBooking: false,
	})
}
