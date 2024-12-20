package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendNormalGuardWebsocketData(bookingId primitive.ObjectID, isMainGuard bool) {
	if bookingId.IsZero() {
		return
	}

	normalGuardSocketBookingDataDto := GetNormalGuardSocketDataDto(bookingId, isMainGuard)

	if normalGuardSocketBookingDataDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "normalGuardSocketBookingData",
		"payload": normalGuardSocketBookingDataDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}

	if dataBytes == nil {
		return
	}

	guardIds := []primitive.ObjectID{}
	if normalGuardSocketBookingDataDto.SecurityGuardDetails != nil {
		for _, guard := range *normalGuardSocketBookingDataDto.SecurityGuardDetails {
			if guard.Role == "leader" {
				continue
			}
			guardIds = append(guardIds, guard.Id)
		}
	}

	filter := bson.M{
		"$or": []bson.M{
			{"bookingId": bookingId},
			{"roleId": bson.M{"$in": guardIds}},
		},
	}

	abc, _ := json.Marshal(filter)
	fmt.Println(string(abc))
	fmt.Println("guardIds", guardIds)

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
