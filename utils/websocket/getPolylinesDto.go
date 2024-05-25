package websocket

import (
	"security_provider_backend/dto/websockets"
)

func GetPolylinesDto(data websockets.SendPolylinesClientToServer) *websockets.SendPolylinesServerToClient {

	polylinesObj := websockets.SendPolylinesServerToClient{
		Polylines: data.Body.Payload.Polylines,
	}

	return &polylinesObj
}
