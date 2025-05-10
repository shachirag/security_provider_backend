package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary accept route
// @Tags guard bookings
// @Description accept route
// @Accept multipart/form-data
// @Param Authorization header	string true	"Authentication header"
// @Param guard body guardBookings.AddEmergencyReqDto true "accept route"
// @Produce json
// @Success 200 {object} guardBookings.AddEmergencyResDto
// @Router /guard/bookings/add-emergency [put]
func AddEmergency(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.AddEmergencyReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AddEmergencyResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	var booking entity.BookingEntity
	result := bookingColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardBookings.AddEmergencyResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AddEmergencyResDto{
			Status:  false,
			Message: "internal server error",
		})
	}

	err = result.Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AddEmergencyResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	id := primitive.NewObjectID()

	update := bson.M{
		"$addToSet": bson.M{
			"emergency": bson.M{
				"$each": []entity.Emergency{
					{
						Id:             id,
						Status:         data.Status,
						EmergencyName:  data.EmergencyName,
						IsAlertActive:  true,
						IsAdminClickOk: false,
						CurrentLocation: entity.CurrentLocation{
							Coordinates: []float64{data.Longitude, data.Latitude},
							Type:        "Point",
							Address:     data.Address,
						},
					},
				},
			},
		},
		"$set": bson.M{
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AddEmergencyResDto{
			Status:  false,
			Message: "Failed to update booking data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(guardBookings.AddEmergencyResDto{
			Status:  false,
			Message: "booking not found",
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, true, false, false, false)

	return c.Status(fiber.StatusOK).JSON(guardBookings.AddEmergencyResDto{
		Status:  true,
		Message: "Success",
	})
}
