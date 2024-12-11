package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetNewPolylinesDto(bookingId primitive.ObjectID) *websockets.NewPolylinesServerToClientDto {

	var booking entity.BookingEntity

	filter := bson.M{
		"_id": bookingId,
	}

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return nil
	}

	var newPolylines []websockets.GuardLocationToPickupLocationPolylines
	if booking.GuardLocationToPickupLocationPolylines != nil {
		for _, polyline := range *booking.GuardLocationToPickupLocationPolylines {
			if polyline.GuardRole == "leader" {
				for _, polyline := range polyline.Polylines {
					newPolylines = append(newPolylines, websockets.GuardLocationToPickupLocationPolylines{
						Lat: polyline.Lat,
						Lng: polyline.Lng,
					})
				}
			}
		}
	}

	newPolylinesObj := websockets.NewPolylinesServerToClientDto{
		GuardLocationToPickupLocationPolylines: newPolylines,
	}

	return &newPolylinesObj
}
