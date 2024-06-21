package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary get real time data
// @Description get real time data
// @Tags admin bookings
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} bookings.GetRealTimeData
// @Router /admin/bookings/get-not-real-data [get]
func GetNotRealTimeData(c *fiber.Ctx) error {

	filter := bson.M{"role": "admin"}

	update := bson.M{
		"$unset": bson.M{
			"bookingId": "",
		},
	}

	_, err := database.GetCollection("websocketConnection").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(bookings.GetRealTimeData{
			Status:  false,
			Message: "An error occurred while unsetting the booking ID.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.GetRealTimeData{
		Status:  true,
		Message: "Real-time data is not available for this booking",
	})
}
