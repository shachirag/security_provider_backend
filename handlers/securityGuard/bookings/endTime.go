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
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Verify timer OTP
// @Description Verify timer OTP
// @Tags guard bookings
// @Accept application/json
// @Produce json
// @Success 200 {object} guardBookings.EndTimeForBookingResDto
// @Router /guard/bookings/end-timer [put]
func EndTimeForBooking(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		booking     entity.BookingEntity
	)

	guardData := middleware.GetMiddlewareData(c)

	timerPricePerMinute, err := GetPricePerMinute()
	if err != nil {
		return c.Status(500).JSON(guardBookings.VerifyTimerOtpForBookingResDto{
			Status:  false,
			Message: "Failed to get price",
		})
	}

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	err = bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(guardBookings.EndTimeForBookingResDto{
				Status:  false,
				Message: "No OTP Found",
			})
		}

		return c.Status(500).JSON(guardBookings.EndTimeForBookingResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if booking.Assist == nil || len(booking.Assist.Timer) == 0 {
		return c.Status(400).JSON(guardBookings.EndTimeForBookingResDto{
			Status:  false,
			Message: "No ongoing timer found",
		})
	}

	endTime := time.Now().UTC()

	lastIndex := len(booking.Assist.Timer) - 1
	booking.Assist.Timer[lastIndex].EndTime = &endTime
	duration := endTime.Sub(booking.Assist.Timer[lastIndex].StartTime)

	minutes := int64(duration.Minutes())
	if duration.Seconds() < 60 {
		minutes = 1
	} else if duration.Seconds() > 30 {
		minutes = minutes + 1
	}

	booking.Assist.Timer[lastIndex].Minutes = minutes

	totalMinutes := int64(0)
	for _, timer := range booking.Assist.Timer {
		totalMinutes += timer.Minutes
	}

	totalCost := float64(totalMinutes) * timerPricePerMinute
	update := bson.M{
		"$set": bson.M{
			"assist.status":       "inactive",
			"assist.timer":        booking.Assist.Timer,
			"assist.totalMinutes": totalMinutes,
			"assist.totalCost":    totalCost,
		},
	}

	_, err = bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to update status: " + err.Error(),
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, false, false, true)

	return c.Status(200).JSON(guardBookings.EndTimeForBookingResDto{
		Status:  true,
		Message: "Timer Stopped",
	})
}

func GetPricePerMinute() (float64, error) {
	var pricePerMinute entity.MiscTimerPricePerMinuteEntity

	miscColl := database.GetCollection("misc")

	filter := bson.M{
		"_id": "timerPerMinutePrice",
	}
	err := miscColl.FindOne(ctx, filter).Decode(&pricePerMinute)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return 0, nil
		}
		return 0, err
	}

	return pricePerMinute.Price, nil
}
