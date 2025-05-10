package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary endMainTimerOrStartExtraTime
// @Description endMainTimerOrStartExtraTime
// @Tags customer bookings
// @Accept application/json
// @Param guard body commonApis.EndMainTimerOrStartExtraTimeReqDto true "Verify 4 digit OTP"
// @Produce json
// @Success 200 {object} commonApis.EndMainTimerOrStartExtraTimeResDto
// @Router /guard/bookings/endMainTimerOrStartExtraTime [put]
func EndMainTimerOrStartExtraTime(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        commonApis.EndMainTimerOrStartExtraTimeReqDto
		booking     entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":     "ongoing",
		"customerId": customerData.Id,
		"isDeleted":  false,
	}

	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
				Status:  false,
				Message: "Booking not found",
			})
		}

		return c.Status(500).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
			Status:  false,
			Message: "Internal server error, while fetching the booking: " + err.Error(),
		})
	}

	var update bson.M
	var isExtraTimeOrEnded bool
	var totalPrice float64 = 0
	switch data.Type {
	case "endMainTime":
		isExtraTimeOrEnded = false
		update = bson.M{
			"$set": bson.M{
				"bookingTimerMain.status":                            "ended",
				"bookingTimerMain.isCustomerGivePermissionToEndTrip": true,
				"bookingTimerMain.endTime":                           time.Now().UTC(),
			},
		}

	case "startExtraTimer":
		if booking.BookingTimerMain.Status != "ended" {
			return c.Status(400).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
				Status:  false,
				Message: "Main timer must be ended before starting extra time",
			})
		}
		isExtraTimeOrEnded = true
		update = bson.M{
			"$set": bson.M{
				"bookingTimerMain.extraTimer.status":                   "started",
				"bookingTimerMain.extraTimer.extraTimeInMinutes":       0,
				"bookingTimerMain.extraTimer.startTime":                time.Now().UTC(),
				"bookingTimerMain.extraTimer.totalPriceAfterExtraTime": 0,
				"bookingTimerMain.extraTimer.paymentStatus":            "pending",
				"bookingTimerMain.isCustomerGivePermissionToEndTrip":   false,
				"bookingTimerMain.status":                              "ended",
			},
		}

	case "endExtraTimer":
		if data.StopExtraTimer == nil {
			return c.Status(400).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
				Status:  false,
				Message: "StopExtraTimer details are required to end extra time",
			})
		}
		isExtraTimeOrEnded = true
		extraTimeInHours := float64(data.StopExtraTimer.ExtraTimeInMinutes) / 60

		totalPrice = extraTimeInHours * booking.GuardOverTimePrice
		if totalPrice < 1 {
			totalPrice = 1
		}
		update = bson.M{
			"$set": bson.M{
				"bookingTimerMain.extraTimer.extraTimeInMinutes":       data.StopExtraTimer.ExtraTimeInMinutes,
				"bookingTimerMain.extraTimer.totalPriceAfterExtraTime": totalPrice,
				"bookingTimerMain.extraTimer.status":                   "ended",
				"bookingTimerMain.extraTimer.endTime":                  time.Now().UTC(),
				"bookingTimerMain.isCustomerGivePermissionToEndTrip":   true,
			},
		}

	default:
		return c.Status(400).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
			Status:  false,
			Message: "Invalid type provided",
		})
	}

	_, err = bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EndMainTimerOrStartExtraTimeResDto{
			Status:  false,
			Message: "Failed to update booking: " + err.Error(),
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, false, true, false, false, isExtraTimeOrEnded)

	response := commonApis.EndMainTimerOrStartExtraTimeResDto{
		Status:  true,
		Message: "Operation completed successfully",
	}
	if data.Type == "endExtraTimer" {
		response.TotalExtraCharges = totalPrice
	}

	return c.Status(200).JSON(response)
}
