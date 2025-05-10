package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch booking status
// @Description Fetch booking status
// @Tags guard bookings
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
//
// @Produce json
// @Success 200 {object} guardBookings.BokkingStatusResDto
// @Router /guard/bookings/get-booking-status [get]
func CheckBookingStatus(c *fiber.Ctx) error {
	guardData := middleware.GetMiddlewareData(c)

	var bookings []entity.BookingEntity

	var bookingFilter = bson.M{
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"status":    "ongoing",
		"isDeleted": false,
	}

	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BokkingStatusResDto{
			Status:  false,
			Message: "failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BokkingStatusResDto{
			Status:  false,
			Message: "failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		ongoingStatus := bookings[0].OngoingStatus
		return c.Status(fiber.StatusOK).JSON(guardBookings.BokkingStatusResDto{
			Status:        true,
			Message:       "Booking is ongoing for this guard",
			OngoingStatus: ongoingStatus,
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.BokkingStatusResDto{
		Status:  true,
		Message: "No Ongoing Booking",
	})
}
