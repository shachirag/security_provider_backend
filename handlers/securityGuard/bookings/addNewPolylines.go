package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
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

	guardData := middleware.GetMiddlewareData(c)

	var booking entity.BookingEntity
	filter := bson.M{"_id": data.BookingId}

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guardRoleForBooking := ""
	for _, booking := range booking.GuardVechileInformation.Guards {
		if booking.Id == guardData.Id {
			guardRoleForBooking = booking.Role
			break
		}
	}

	if guardRoleForBooking == "" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Guard role not found for this booking",
		})
	}

	var polyLines []entity.Polylines
	for _, polyline := range data.Polylines {
		polyLines = append(polyLines, entity.Polylines{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}

	newPolyline := entity.GuardLocationToPickupLocationPolylines{
		GuardId:   guardData.Id,
		GuardRole: guardRoleForBooking,
		Polylines: polyLines,
	}

	update := bson.M{
		"$addToSet": bson.M{
			"guardLocationToPickupLocationPolylines": newPolyline,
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
	websocket.SendWebsocketBookingData(data.BookingId, true, false, false)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PolylinesResDto{
		Status:  true,
		Message: "Polylines Updated Successfully",
	})
}
