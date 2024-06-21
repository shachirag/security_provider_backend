package websocket

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func GuardRealTimeData(c *fiber.Ctx) error {

	var data bookings.SendRealGuardData
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Failed to parse body")
	}
	fmt.Println(data)

	filter := bson.M{
		"connectionId": data.ConnectionID,
	}

	var update bson.M

	if data.Body.Payload.Flag {
		update = bson.M{
			"$set": bson.M{
				"bookingId": data.Body.Payload.BookingId,
			},
		}
	} else {
		update = bson.M{
			"$unset": bson.M{
				"bookingId": "",
			},
		}
	}

	_, err := database.GetCollection("websocketConnection").UpdateOne(ctx, filter, update)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).SendString("failed to update")
	}

	return c.Status(fiber.StatusOK).SendString("success")
}
