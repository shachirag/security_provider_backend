package guardBookingHandler

import (
	"fmt"
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Add new polylines
// @Description Add new polylines
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guard body guardBookings.SendPolylinesReqDto true "Review data"
// @Produce json
// @Success 200 {object} guardBookings.PolylinesResDto
// @Router /guard/bookings/add-new-polylines [post]
func AddNewPolylines(c *fiber.Ctx) error {
	var data guardBookings.SendPolylinesReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "Invalid request format",
		})
	}

	filter := bson.M{"_id": data.BookingId}

	fmt.Println(data)

	update := bson.M{
		"$set": bson.M{
			"guardLocationToPickupLocationPolylines": data.Polylines,
		},
	}

	_, err := database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PolylinesResDto{
			Status:  false,
			Message: "failed to update polylines",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.PolylinesResDto{
		Status:  true,
		Message: "Polylines Updated Successfully",
		Data:    data.Polylines,
	})
}
