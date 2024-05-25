package websocket

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func WebsocketLocationPolylines(c *fiber.Ctx) error {

	var data websockets.SendPolylinesClientToServer

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Failed to parse body")
	}

	filter := bson.M{"_id": data.Body.Payload.BookingId}

	fmt.Println(data)

	var booking entity.BookingEntity
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).SendString("Booking not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to retrieve booking")
	}

	update := bson.M{
		"$set": bson.M{
			"guardLocationToPickupLocationPolylines": data.Body.Payload.Polylines,
		},
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update booking location")
	}

	guardId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		guardId = booking.GuardVechileInformation.GuardId
	}

	websocket.SendWebsocketPolylinesData(data, guardId, booking.CustomerId)

	return c.Status(fiber.StatusOK).SendString("Success")
}
