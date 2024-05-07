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

// @Summary Fetch booking status
// @Description Fetch booking status
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} guardBookings.BokkingStatusResDto
// @Router /guard/bookings/get-booking-status [get]
func CheckBookingStatus(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	guardData := middleware.GetMiddlewareData(c)

	bookingColl := database.GetCollection("booking")

	if booking.GuardVechileInformation != nil {
		err := bookingColl.FindOne(ctx, bson.M{"guardVechileInformation.guardId": guardData.Id}).Decode(&booking)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(guardBookings.BokkingStatusResDto{
					Status:  false,
					Message: "guard not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BokkingStatusResDto{
				Status:  false,
				Message: "Failed to fetch guard from MongoDB: " + err.Error(),
			})
		}
	}

	if booking.Status == "ongoing" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.BokkingStatusResDto{
			Status:  false,
			Message: "Booking is ongoing for this guard.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.BokkingStatusResDto{
		Status:  true,
		Message: "Success",
	})
}
