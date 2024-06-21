package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary get real time data
// @Description get real time data
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
// @Param bookingId query string true "booking ID"
// @Produce json
// @Success 200 {object} bookings.GetRealTimeData
// @Router /admin/bookings/get-real-data [post]
func GetRealTimeData(c *fiber.Ctx) error {

	bookingIdStr := c.Query("bookingId")
	if bookingIdStr == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetRealTimeData{
			Status:  false,
			Message: "Booking id is required ",
		})
	}

	bookingId, err := primitive.ObjectIDFromHex(bookingIdStr)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetRealTimeData{
			Status:  false,
			Message: "invalid booking id format",
		})
	}

	filter := bson.M{"role": "admin"}

	update := bson.M{
		"$set": bson.M{
			"bookingId": bookingId,
		},
	}

	_, err = database.GetCollection("websocketConnection").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetRealTimeData{
			Status:  false,
			Message: "An error occurred while update booking ID.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.GetRealTimeData{
		Status:  true,
		Message: "You can get real time data",
	})
}
