package guardBookingHandler

import (
	"context"
	"fmt"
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
// @Param Authorization header string true "Authentication header"
// @Param guard body guardBookings.SendPolylinesReqDto true "Review data"
// @Produce json
// @Success 200 {object} guardBookings.PolylinesResDto
// @Router /guard/bookings/add-new-polylines [post]
func AddNewPolylines(c *fiber.Ctx) error {
	ctx := context.Background()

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
	for _, guard := range booking.GuardVechileInformation.Guards {
		if guard.Id == guardData.Id {
			guardRoleForBooking = guard.Role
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

	update := bson.M{
		"$set": bson.M{
			"guardLocationToPickupLocationPolylines.$.polylines": polyLines,
		},
	}

	updateFilter := bson.M{
		"_id": data.BookingId,
		"guardLocationToPickupLocationPolylines.guardId": guardData.Id,
	}

	result, err := database.GetCollection("booking").UpdateOne(ctx, updateFilter, update)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Failed to update polylines: " + err.Error(),
		})
	}

	if result.MatchedCount == 0 {
		fmt.Println("92")
		newPolyline := entity.GuardLocationToPickupLocationPolylines{
			GuardId:   guardData.Id,
			GuardRole: guardRoleForBooking,
			Polylines: polyLines,
		}

		insertUpdate := bson.M{
			"$addToSet": bson.M{
				"guardLocationToPickupLocationPolylines": newPolyline,
			},
		}

		_, err = database.GetCollection("booking").UpdateOne(ctx, filter, insertUpdate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
				Status:  false,
				Message: "Failed to insert new polylines: " + err.Error(),
			})
		}
	}

	websocket.SendWebsocketPolylineData(data.BookingId, booking.CustomerId)
	websocket.SendWebsocketBookingData(data.BookingId, true, false, false)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PolylinesResDto{
		Status:  true,
		Message: "Polylines Updated Successfully",
	})
}
