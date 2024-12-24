package guardBookingHandler

import (
	"fmt"
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary PickUp Point
// @Tags guard bookings
// @Description PickUp Point
// @Param Authorization header	string true	"Authentication header"
// @Param bookingId query string true "booking Id"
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

	guardData := middleware.GetMiddlewareData(c)

	var booking entity.BookingEntity
	filter := bson.M{"_id": bookingObjID}
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	if booking.GuardVechileInformation == nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "guard comes nil",
		})
	}

	isMainGuard := false
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guardData.Id == guard.Id && guard.Role == "leader" {
				isMainGuard = true
			}
		}
	}

	var customer entity.CustomerEntity
	customerFilter := bson.M{"_id": booking.CustomerId}
	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding customer " + err.Error(),
		})
	}

	customerPaymentStatusFilter := bson.M{
		"customerId": booking.CustomerId,
		"$or": []bson.M{
			{"assist.paymentStatus": "pending"},
			{"bookingTimerMain.extraTimer.paymentStatus": "pending"},
		},
	}

	counts, err := database.GetCollection("booking").CountDocuments(ctx, customerPaymentStatusFilter)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to get customer payment status counts",
		})
	}

	if counts > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Previous payment is pending from Customer Side.",
		})
	}

	// if booking.GuardVechileInformation != nil {
	// 	if booking.GuardVechileInformation.GuardId != guardData.Id {
	// 		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
	// 			Status:  false,
	// 			Message: "The provided guard ID does not match the assigned guard for this booking",
	// 		})
	// 	}
	// }

	if booking.GuardVechileInformation != nil {
		var bookingFilter = bson.M{
			"guardVechileInformation.guards": bson.M{
				"$elemMatch": bson.M{
					"id": guardData.Id,
				},
			},
			"status": "ongoing",
		}

		guardBookingCounts, err := database.GetCollection("booking").CountDocuments(ctx, bookingFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "failed to fetch bookings",
			})
		}

		if guardBookingCounts > 0 {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "This security guard has already ongoing booking associated with them",
			})
		}
	}

	if booking.GuardVechileInformation != nil {
		var bookingFilter = bson.M{
			"customerId": booking.CustomerId,
			"status":     "ongoing",
		}

		customerBookingCounts, err := database.GetCollection("booking").CountDocuments(ctx, bookingFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "failed to fetch bookings",
			})
		}

		if customerBookingCounts > 0 {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "This Customer has already ongoing booking associated with them",
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"ongoingStatus": "Enroute to Customer",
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

	if customer.DeviceInfo.Token != "" && customer.DeviceInfo.Type != "" {
		title := "Guard Enroute"
		body := "The security guard has left their location and is on the way to your place."

		notifData := map[string]string{
			"type":        "guard-enroute",
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		utils.SendNotificationToUser(customer.DeviceInfo.Token, customer.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
	}
	// fmt.Println("isNormalGuardSendSocket", isNormalGuardSendSocket)
	fmt.Println("guard email", guardData.Email)
	websocket.SendWebsocketBookingData(bookingObjID, true, false, true, false, false)
	websocket.SendNormalGuardWebsocketData(booking.Id, isMainGuard)

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}
