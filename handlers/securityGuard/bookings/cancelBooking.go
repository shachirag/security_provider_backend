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

// @Summary cancel booking
// @Tags guard bookings
// @Description cancel booking
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guard body guardBookings.CancelBookingReqDto true "forgot password for Customer"
// @Param bookingId query string true "booking Id"
// @Param status query string false "change status"
// @Produce json
// @Success 200 {object} guardBookings.CancelBookingResDto
// @Router /guard/bookings/cancel-booking [put]
func CancelBooking(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.CancelBookingReqDto
	)

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	status := c.Query("status")

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	filter := bson.M{"_id": bookingObjID}

	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		if booking.BookingTimerMain.ExtraTimer.Status == "started" {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.CancelBookingResDto{
				Status:  false,
				Message: "Booking cannot be cancelled as Extra Timer is already started.",
			})
		}
	}

	if booking.Assist != nil {
		if booking.Assist.Status == "active" {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.CancelBookingResDto{
				Status:  false,
				Message: "Booking cannot be cancelled as assist Timer is already started.",
			})
		}
	}

	isMainGuard := false
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guardData.Id == guard.Id && guard.Role == "leader" {
				isMainGuard = true
			}
		}
	}

	update := bson.M{
		"$set": bson.M{
			"status":            status,
			"cancelBy.reason":   data.CancelReason,
			"ongoingStatus":     "rejected",
			"cancelBy.id":       guardData.Id,
			"cancelBy.type":     "guard",
			"cancelBy.cancelOn": time.Now().UTC(),
			"updatedAt":         time.Now().UTC(),
		},
	}

	result, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "Error by update booking",
		})
	}

	var user entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(c.Context(), bson.M{"_id": booking.CustomerId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "Error finding customer: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.CancelBookingResDto{
			Status:  false,
			Message: "No Documents were modified",
		})
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, false, true)
	websocket.SendNormalGuardWebsocketData(bookingObjID, isMainGuard)

	err = FreezeRelatedChannels(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error freezing chat channels: " + err.Error(),
		})
	}

	if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
		title := "Booking Cancelled"
		body := fmt.Sprintf("Your booking has been cancelled; Reason: %v.", data.CancelReason)

		notifData := map[string]string{
			"type":        "booking-cancelled",
			"reason":      data.CancelReason,
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
	}

	response := guardBookings.CancelBookingResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
