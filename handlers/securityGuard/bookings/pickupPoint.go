package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary PickUp Point
// @Tags guard bookings
// @Description PickUp Point
// @Param bookingId query string true "booking Id"
// @Param guardId query string true "guard Id"
// @Param status query string true "Status: Enroute to Customer, On the Location, Enroute to Destination 1" Enums(Enroute to Customer, On the Location, Enroute to Destination 1)
// @Produce json
// @Success 200 {object} guardBookings.PickupDetailResDto
// @Router /guard/bookings/pickUp-point [put]
func GetPickUpPoint(c *fiber.Ctx) error {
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

	guardId := c.Query("guardId")
	if guardId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Guard Id is mandatary",
		})
	}
	guardObjID, err := primitive.ObjectIDFromHex(guardId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Invalid guard ID",
		})
	}

	var booking entity.BookingEntity
	filter := bson.M{"_id": bookingObjID}
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	if booking.GuardVechileInformation != nil {
		if booking.GuardVechileInformation.GuardId != guardObjID {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "The provided guard ID does not match the assigned guard for this booking",
			})
		}
	}

	status := c.Query("status")

	update := bson.M{
		"$set": bson.M{
			"ongoingStatus": status,
			"status":        "ongoing",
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
