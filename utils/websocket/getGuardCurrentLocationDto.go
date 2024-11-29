package websocket

import (
	"security_provider_backend/dto/websockets"
)

func GetGuardCurrentLocationDto(data websockets.SendGuardLocationClientToServer) *websockets.SendGuardLocationServerToClient {

	guardLocationObj := websockets.SendGuardLocationServerToClient{
		GuardId:               data.Body.Payload.GuardId,
		GuardRole:             data.Body.Payload.GuardRole,
		Coordinates:           []float64{data.Body.Payload.Location.Longitude, data.Body.Payload.Location.Latitude},
		Type:                  "Point",
		RemainingDistanceInKm: data.Body.Payload.RemainingDistanceInKm,
		Heading:               data.Body.Payload.Heading,
		DestinationStatus:     data.Body.Payload.DestinationStatus,
	}

	return &guardLocationObj
}
