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

func WebsocketLocation(c *fiber.Ctx) error {

	var data websockets.SendGuardLocationClientToServer

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Failed to parse body")
	}

	fmt.Println(data)

	filter := bson.M{"_id": data.Body.Payload.BookingId}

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
			"guardCurrentLocation": entity.GuardCurrentLocation{
				Coordinates: []float64{data.Body.Payload.Location.Longitude, data.Body.Payload.Location.Latitude},
				Type:        "Point",
			},
			"remainingDistanceInKm": data.Body.Payload.RemainingDistanceInKm,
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

	websocket.SendWebsocketGuardCurrentLocationData(data, guardId, booking.CustomerId)

	return c.Status(fiber.StatusOK).SendString("Success")
}
