package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendWebsocketAdminUnreadCountsData(adminId primitive.ObjectID, unreadCounts int64) {

	adminUnreadCountsDto := GetAdminUnreadCountsDto(unreadCounts)

	if adminUnreadCountsDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "adminUnreadCounts",
		"payload": adminUnreadCountsDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}

	if dataBytes == nil {
		return
	}

	filter := bson.M{
		"roleId": adminId,
	}

	abc, _ := json.Marshal(filter)
	fmt.Println(string(abc))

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
