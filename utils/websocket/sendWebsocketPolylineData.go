package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendWebsocketPolylineData(bookingId primitive.ObjectID, customerId primitive.ObjectID) {
	if bookingId.IsZero() {
		return
	}

	newPolylinesDto := GetNewPolylinesDto(bookingId)

	if newPolylinesDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "polyline",
		"payload": newPolylinesDto,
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
			{"bookingId": bookingId},
			{"roleId": customerId},
		},
	}

	// abc, _ := json.Marshal(filter)
	// fmt.Println(string(abc))

	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)
	if err == nil {
		defer cur.Close(ctx)
		websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
		err = cur.All(ctx, &websocketConnectionEntities)
		if err == nil && len(websocketConnectionEntities) > 0 {
			for _, ws := range websocketConnectionEntities {
				err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
				if err != nil {
					fmt.Println("websocket failed", err)
				}
			}
		}
	}
}
