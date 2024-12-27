package guardBookingHandler

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Update admin
// @Description Update admin
// @Tags guard bookings
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.GetUpdateEmergencyToastResDto
// @Router /guard/bookings/end-emergency [put]
func EndEmergency(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		booking     entity.BookingEntity
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"emergency": bson.M{
			"$elemMatch": bson.M{
				"isAlertActive": true,
			},
		},
	}

	result := bookingColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GetUpdateEmergencyToastResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err := result.Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	abc, _ := json.Marshal(filter)
	fmt.Println(string(abc))

	update := bson.M{
		"$set": bson.M{
			"emergency.$[elem].isAlertActive": false, 
			"updatedAt":                       time.Now().UTC(),
		},
	}

	arrayFilters := []interface{}{
		bson.M{"elem.isAlertActive": true}, 
	}

	updateRes, err := bookingColl.UpdateOne(ctx, filter, update, options.Update().SetArrayFilters(options.ArrayFilters{Filters: arrayFilters}))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "Failed to update booking data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "booking not found",
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, true, false, false)

	return c.Status(fiber.StatusOK).JSON(bookings.GetUpdateEmergencyToastResDto{
		Status:  true,
		Message: "Successfully Ok",
	})
}
