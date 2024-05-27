package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Add new polylines
// @Description Add new polylines
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guard body guardBookings.SendPolylinesReqDto true "Review data"
// @Produce json
// @Success 200 {object} guardBookings.PolylinesResDto
// @Router /guard/bookings/add-new-polylines [post]
func AddNewPolylines(c *fiber.Ctx) error {
	var data guardBookings.SendPolylinesReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Invalid request format",
		})
	}

	var booking entity.BookingEntity
	filter := bson.M{"_id": data.BookingId}

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"guardLocationToPickupLocationPolylines": data.Polylines,
		},
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "failed to update polylines",
		})
	}

	websocket.SendWebsocketPolylineData(data.BookingId, booking.CustomerId)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PolylinesResDto{
		Status:  true,
		Message: "Polylines Updated Successfully",
	})
}
