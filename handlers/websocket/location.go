package websocket

import (
	"encoding/json"
	"fmt"
	"math"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func WebsocketLocation(c *fiber.Ctx) error {
	var data websockets.SendGuardLocationClientToServer

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Failed to parse body")
	}

	abc, _ := json.Marshal(data)
	fmt.Println(string(abc))

	filter := bson.M{"_id": data.Body.Payload.BookingId}

	var booking entity.BookingEntity
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).SendString("Booking not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to retrieve booking")
	}

	var customer entity.CustomerEntity
	customerFilter := bson.M{"_id": booking.CustomerId}
	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to retrieve customer")
	}

	newLocation := entity.GuardCurrentLocation{
		GuardId:                      data.Body.Payload.GuardId,
		GuardRole:                    data.Body.Payload.GuardRole,
		Coordinates:                  []float64{data.Body.Payload.Location.Longitude, data.Body.Payload.Location.Latitude},
		Type:                         "Point",
		RemainingDistanceInKm:        data.Body.Payload.RemainingDistanceInKm,
		Heading:                      data.Body.Payload.Heading,
		GuardLastLocationUpdatedTime: Ptr(time.Now().UTC()),
	}

	// Check if guardId exists
	bookingFilter := bson.M{
		"_id":                          data.Body.Payload.BookingId,
		"guardCurrentLocation.guardId": data.Body.Payload.GuardId,
	}

	update := bson.M{
		"$set": bson.M{
			"guardCurrentLocation.$": newLocation,
		},
	}

	result, err := database.GetCollection("booking").UpdateOne(ctx, bookingFilter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update guard location")
	}

	// If guardId not found, insert new location
	if result.MatchedCount == 0 {
		insertFilter := bson.M{"_id": data.Body.Payload.BookingId}
		insertUpdate := bson.M{
			"$addToSet": bson.M{
				"guardCurrentLocation": newLocation,
			},
		}
		_, err = database.GetCollection("booking").UpdateOne(ctx, insertFilter, insertUpdate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to insert new guard location")
		}
	}

	if data.Body.Payload.GuardRole == "leader" {
		_, err = database.GetCollection("booking").UpdateOne(ctx, filter, bson.M{
			"$set": bson.M{"ongoingStatus": data.Body.Payload.DestinationStatus},
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to update ongoing status")
		}
	}

	websocket.SendWebsocketGuardCurrentLocationData(data, booking.CustomerId)

	var pickupLocation []float64
	if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
		pickupLocation = booking.OnSiteLocation.Site.Coordinates
	} else if booking.Type == "Security Ride Share" && booking.Location != nil {
		pickupLocation = booking.Location.PickUp.Coordinates
	} else if booking.Type == "Entourage" && booking.Entourage != nil {
		if len(booking.Entourage.MoreLocations) > 0 {
			pickupLocation = booking.Entourage.MoreLocations[0].Coordinates
		}
	}

	if pickupLocation != nil {
		distance := CalculateDistance(
			data.Body.Payload.Location.Latitude,
			data.Body.Payload.Location.Longitude,
			pickupLocation[1],
			pickupLocation[0],
		)

		if distance <= 0.1 && !booking.GuardNearByNotificationSent {
			if data.Body.Payload.GuardRole == "leader" {
				title := "Guard Nearby"
				body := "Guard is within 100 meters of the pickup location."
				notifData := map[string]string{
					"type":        "guard-nearby",
					"bookingId":   data.Body.Payload.BookingId.Hex(),
					"bookingType": booking.Type,
				}

				utils.SendNotificationToUser(
					customer.DeviceInfo.Token,
					customer.DeviceInfo.Type,
					title,
					body,
					notifData,
					booking.CustomerId,
				)

				_, err := database.GetCollection("booking").UpdateOne(ctx, filter, bson.M{
					"$set": bson.M{"guardNearByNotificationSent": true},
				})
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).SendString("Failed to update notification flag")
				}
			}
		}
	}

	var destinationCoordinates []float64
	if booking.Type == "Security Ride Share" && booking.SubType != nil && *booking.SubType == "Single Ride" && booking.Location != nil {
		destinationCoordinates = booking.Location.Drop.Coordinates
	}

	if destinationCoordinates != nil {
		distanceToDestination := CalculateDistance(
			data.Body.Payload.Location.Latitude,
			data.Body.Payload.Location.Longitude,
			destinationCoordinates[1],
			destinationCoordinates[0],
		)

		if distanceToDestination <= 0.5 && !booking.GuardNearDestinationNotificationSent {
			title := "Near Destination"
			// body := "You are within 500 meters of your destination. Would you like to extend the booking or end it?"
			body := "You are within 500 meters of your destination."

			notifData := map[string]string{
				"type":        "near-destination",
				"bookingId":   data.Body.Payload.BookingId.Hex(),
				"bookingType": booking.Type,
			}

			utils.SendNotificationToUser(
				customer.DeviceInfo.Token,
				customer.DeviceInfo.Type,
				title,
				body,
				notifData,
				booking.CustomerId,
			)

			_, err := database.GetCollection("booking").UpdateOne(ctx, filter, bson.M{
				"$set": bson.M{"guardNearDestinationNotificationSent": true},
			})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Failed to update notification flag")
			}
		}
	}

	return c.Status(fiber.StatusOK).SendString("Success")
}

func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371e3

	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c / 1000 // Convert to kilometers
}

func Ptr[T any](v T) *T {
	return &v
}
