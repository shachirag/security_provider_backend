package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Complete booking
// @Tags guard bookings
// @Description Complete booking
// @Param bookingId query string true "booking Id"
// @Produce json
// @Success 200 {object} guardBookings.PickupDetailResDto
// @Router /guard/bookings/complete-booking [put]
func CompleteBooking(c *fiber.Ctx) error {

	bookingId := c.Query("bookingId")
	if bookingId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Booking Id is mandatary",
		})
	}

	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	filter := bson.M{"_id": bookingObjID}

	update := bson.M{
		"$set": bson.M{
			"status":        "completed",
			"ongoingStatus": "completed",
			"updatedAt":     time.Now().UTC(),
		},
	}

	result, err := database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to change status: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "No documents were modified",
		})
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, false, true)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}
