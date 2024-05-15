package guardBookingHandler

// import (
// 	"security_provider_backend/database"
// 	guardBookings "security_provider_backend/dto/securityGuard/bookings"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils/websocket"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary PickUp Point
// // @Tags guard bookings
// // @Description PickUp Point
// // @Param bookingId query string true "booking Id"
// // @Param booking body guardBookings.PickupArrivedDetailReqDto true "Review data"
// // @Produce json
// // @Success 200 {object} guardBookings.PickupDetailResDto
// // @Router /guard/bookings/pickUp-arrived [put]
// func GetPickUpArrived(c *fiber.Ctx) error {

// 	var (
// 		bookingColl = database.GetCollection("booking")
// 		data        guardBookings.PickupArrivedDetailReqDto
// 		booking     entity.BookingEntity
// 	)

// 	bookingId := c.Query("bookingId")
// 	if bookingId == "" {
// 		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Booking ID is required",
// 		})
// 	}

// 	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Invalid booking ID",
// 		})
// 	}

// 	err = c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Failed to parse request body: " + err.Error(),
// 		})
// 	}

// 	filter := bson.M{"_id": bookingObjID}

// 	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
// 	if err != nil {
// 		return c.Status(fiber.StatusNotFound).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Booking not found: " + err.Error(),
// 		})
// 	}

// 	if booking.Otp != data.Otp {
// 		return c.Status(fiber.StatusUnauthorized).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Invalid OTP",
// 		})
// 	}

// 	update := bson.M{
// 		"$set": bson.M{
// 			"ongoingStatus": "On the Location",
// 			"updatedAt":     time.Now().UTC(),
// 		},
// 	}

// 	_, err = bookingColl.UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
// 			Status:  false,
// 			Message: "Failed to update status: " + err.Error(),
// 		})
// 	}

// 	websocket.SendWebsocketBookingData(bookingObjID, true, false, true)

// 	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupDetailResDto{
// 		Status:  true,
// 		Message: "Status updated successfully",
// 	})
// }
