package guardBookingHandler

import (
	"errors"
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding admin " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"status":               "completed",
			"ongoingStatus":        "completed",
			"completedBookingTime": time.Now().UTC(),
			"updatedAt":            time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		result, err := database.GetCollection("booking").UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update booking")
		}

		if result.ModifiedCount == 0 {
			return nil, errors.New("no Documents were Modified")
		}

		if booking.GuardVechileInformation != nil {
			guardId := booking.GuardVechileInformation.GuardId
			vehicleId := booking.GuardVechileInformation.VehicleId

			guardUpdate := bson.M{
				"$set": bson.M{
					"isAvailable": true,
				},
			}

			securityGuardFilter := bson.M{"_id": guardId}
			_, err = database.GetCollection("securityGuard").UpdateOne(sessCtx, securityGuardFilter, guardUpdate)
			if err != nil {
				return nil, errors.New("failed to update Security Guard")
			}

			vehicleUpdate := bson.M{
				"$set": bson.M{
					"isAvailable": true,
				},
			}

			vehicleFilter := bson.M{"_id": vehicleId}
			_, err = database.GetCollection("vehicle").UpdateOne(sessCtx, vehicleFilter, vehicleUpdate)
			if err != nil {
				return nil, errors.New("failed to update Vehicle")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, false, true)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}
