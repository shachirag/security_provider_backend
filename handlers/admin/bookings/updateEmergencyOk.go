package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update admin
// @Description Update admin
// @Tags admin authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param emergencyId query string true "emergency ID"
// @Produce json
// @Success 200 {object} bookings.GetUpdateEmergencyToastResDto
// @Router /admin/bookings/update-emergency-status [put]
func UpdateEmergencyStatus(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		booking     entity.BookingEntity
	)

	emergencyId := c.Query("emergencyId")

	emergencyObjID, err := primitive.ObjectIDFromHex(emergencyId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	filter := bson.M{
		"emergency": bson.M{
			"$elemMatch": bson.M{
				"id": emergencyObjID,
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

	err = result.Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	var guard entity.SecurityGuardEntity
	if booking.GuardVechileInformation != nil {
		guardFilter := bson.M{
			"_id": booking.GuardVechileInformation.GuardId,
		}
		err = database.GetCollection("securityGuard").FindOne(ctx, guardFilter).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
				Status:  false,
				Message: "failed to fetch guard",
			})
		}
	}

	// var customer entity.CustomerEntity
	// customerFilter := bson.M{
	// 	"_id": booking.CustomerId,
	// }

	// abc, _ := json.Marshal(customerFilter)
	// fmt.Println(string(abc))

	// err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpdateEmergencyToastResDto{
	// 		Status:  false,
	// 		Message: "failed to fetch customer" + err.Error(),
	// 	})
	// }

	update := bson.M{
		"$set": bson.M{
			"emergency.$.isAdminClickOk": true,
			"updatedAt":                  time.Now().UTC(),
		},
	}

	updateRes, err := bookingColl.UpdateOne(ctx, filter, update)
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

	websocket.SendWebsocketBookingData(booking.Id, false, true, false)

	if booking.GuardVechileInformation != nil {
		if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
			title := "Admin Action Taken"
			body := "The admin has taken action on the emergency you reported."

			notifData := map[string]string{
				"type":        "admin-action",
				"bookingId":   booking.Id.Hex(),
				"bookingType": booking.Type,
			}

			utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, title, body, notifData, booking.GuardVechileInformation.GuardId)
		}
	}

	// if customer.DeviceInfo.Token != "" && customer.DeviceInfo.Type != "" {
	// 	title := "Admin Action Taken"
	// 	body := "The admin has responded to your emergency reported"

	// 	notifData := map[string]string{
	// 		"type":        "admin-action",
	// 		"bookingId":   booking.Id.Hex(),
	// 		"bookingType": booking.Type,
	// 	}
	// 	utils.SendNotificationToUser(customer.DeviceInfo.Token, customer.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
	// }

	return c.Status(fiber.StatusOK).JSON(bookings.GetUpdateEmergencyToastResDto{
		Status:  true,
		Message: "Successfully Ok",
	})
}
