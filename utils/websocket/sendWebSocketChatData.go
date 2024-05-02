package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
)

func SendWebsocketChatData(data websockets.SendMessageClientToServer) {

	if data.Body.Payload.BookingId.IsZero() {
		return
	}

	chatDto := GetChatDto(data)

	if chatDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "message",
		"payload": chatDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}

	if dataBytes == nil {
		return
	}

	// filter := bson.M{"roleId": data.Body.Payload.SendTo.Id}

	filter := bson.M{
		"$or": []bson.M{
			{"roleId": data.Body.Payload.SendTo.Id},
			{"roleId": data.Body.Payload.SendBy.Id},
		},
	}

	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)
	if err == nil {
		defer cur.Close(ctx)
		websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
		err = cur.All(ctx, &websocketConnectionEntities)
		if err == nil && len(websocketConnectionEntities) > 0 {
			for _, ws := range websocketConnectionEntities {
				err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
				if err != nil {
					fmt.Println(err)
				}
			}
		}
	}
}
