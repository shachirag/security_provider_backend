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
// @Param booking body guardBookings.PickupArrivedDetailReqDto true "Review data"
// @Produce json
// @Success 200 {object} guardBookings.PickupDetailResDto
// @Router /guard/bookings/pickUp-arrived [put]
func GetPickUpArrived(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.PickupArrivedDetailReqDto
		booking     entity.BookingEntity
	)

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	// status := c.Query("status")

	filter := bson.M{"_id": bookingObjID}

	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"ongoingStatus": "On the Location",
			"updatedAt":     time.Now().UTC(),
		},
	}

	if booking.Otp == data.Otp {
		_, err = bookingColl.UpdateOne(ctx, filter, update)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "Failed to change status: " + err.Error(),
			})
		}
	} else {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, false, true)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}

// @Param status query string true "Status: Enroute to Customer, On the Location, Enroute to Destination 1" Enums(Enroute to Customer, On the Location, Enroute to Destination 1)
