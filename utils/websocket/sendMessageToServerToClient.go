package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendWebsocketAdminCountData(adminId primitive.ObjectID, unreadCountDto interface{}) {
	dataMap := map[string]interface{}{
		"action":  "admin-unread-counts",
		"payload": unreadCountDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}

	if dataBytes == nil {
		return
	}

	filter := bson.M{"roleId": adminId}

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
