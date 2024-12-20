package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetNormalGuardSocketDataDto(bookingId primitive.ObjectID, isMainGuard bool) *websockets.NormalGuardSocketDataDto {

	var booking entity.BookingEntity

	filter := bson.M{
		"_id": bookingId,
	}

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return nil
	}

	var guardInfo []websockets.SecurityGuardDetails
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			guardInfo = append(guardInfo, websockets.SecurityGuardDetails{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Email:     guard.Email,
				Role:      guard.Role,
			})
		}
	}

	newPolylinesObj := websockets.NormalGuardSocketDataDto{
		Status:               booking.Status,
		OngoingSatus:         booking.OngoingStatus,
		IsMainGuard:          isMainGuard,
		SecurityGuardDetails: &guardInfo,
	}

	return &newPolylinesObj
}
