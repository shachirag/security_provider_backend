package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch booking status
// @Description Fetch booking status
// @Tags customer booking
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} commonApis.CheckBookinStatusRes
// @Router /customer/bookings/get-booking-status [get]
func CheckBookingStatus(c *fiber.Ctx) error {
	customerData := middleware.GetMiddlewareData(c)

	var bookings []entity.BookingEntity
	var bookingFilter = bson.M{
		"customerId": customerData.Id,
		"status":     "ongoing",
		"isDeleted":  false,
	}

	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		ongoingStatus := bookings[0].OngoingStatus
		return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
			Status:           true,
			Message:          "Booking is ongoing for this customer",
			IsOngoingBooking: true,
			OngoingStatus:    ongoingStatus,
		})
	}

	paymentStatusAssistFilter := bson.M{
		"customerId":           customerData.Id,
		"assist.paymentStatus": "pending",
		"isDeleted":            false,
	}

	cursor, err = database.GetCollection("booking").Find(ctx, paymentStatusAssistFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		paymentStatus := bookings[0].Assist.PaymentStatus
		return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
			Status:        true,
			Message:       "Your previous payment is still pending. Please clear it before proceeding.",
			PaymentStatus: &paymentStatus,
			BookingId:     &bookings[0].Id,
		})
	}

	paymentStatusExtraFilter := bson.M{
		"customerId": customerData.Id,
		"bookingTimerMain.extraTimer.paymentStatus": "pending",
		"isDeleted": false,
	}

	cursor, err = database.GetCollection("booking").Find(ctx, paymentStatusExtraFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.CheckBookinStatusRes{
			Status:  false,
			Message: "Failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		paymentStatus := "pending"

		return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
			Status:        true,
			Message:       "Your previous payment is still pending. Please clear it before proceeding.",
			PaymentStatus: &paymentStatus,
			BookingId:     &bookings[0].Id,
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.CheckBookinStatusRes{
		Status:           true,
		Message:          "No Ongoing Booking",
		IsOngoingBooking: false,
	})
}
