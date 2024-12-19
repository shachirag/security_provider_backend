package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendWebsocketGuardCurrentLocationData(data websockets.SendGuardLocationClientToServer, customerId primitive.ObjectID) {

	if data.Body.Payload.BookingId.IsZero() {
		return
	}

	guardLocationDto := GetGuardCurrentLocationDto(data)

	if guardLocationDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "location",
		"payload": guardLocationDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}

	if dataBytes == nil {
		return
	}

	filter := bson.M{
		"$or": []bson.M{
			{"bookingId": data.Body.Payload.BookingId},
			{"roleId": customerId},
		},
	}

	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)
	if err == nil {
		defer cur.Close(ctx)
		websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
		err = cur.All(ctx, &websocketConnectionEntities)
		if err == nil && len(websocketConnectionEntities) > 0 {
			for _, ws := range websocketConnectionEntities {
				if ws.RoleId == customerId {
					if data.Body.Payload.GuardRole != "leader" {
						continue
					}
				}
				err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
				if err != nil {
					fmt.Println(err)
				}
			}
		}
	}
}
