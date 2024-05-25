package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetChatDto(data websockets.SendMessageClientToServer) *websockets.SendMessageServerToClient {
	// var booking entity.BookingEntity

	// filter := bson.M{
	// 	"_id": data.Body.Payload.BookingId,
	// }

	// err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	// if err != nil {
	// 	return nil
	// }

	chatObj := websockets.SendMessageServerToClient{
		BookingId:    data.Body.Payload.BookingId,
		MessageType:  data.Body.Payload.MessageType,
		ChatRoomType: data.Body.Payload.ChatRoomType,
		Message:      data.Body.Payload.Message,
		SendBy: websockets.ServerToClientSendBy{
			Id:   data.Body.Payload.SendBy.Id,
			Role: data.Body.Payload.SendBy.Role,
		},
		CreatedAt: time.Now().UTC(),
		SendTo: websockets.ServerToClientSendTo{
			Id:     data.Body.Payload.SendTo.Id,
			Role:   data.Body.Payload.SendTo.Role,
			Status: getMessageStatus(data.Body.Payload.SendTo.Id),
		},
	}

	return &chatObj
}

func getMessageStatus(senderID primitive.ObjectID) string {
	var connection entity.WebsocketConnectionEntity
	err := database.GetCollection("websocketConnection").FindOne(ctx, bson.M{"roleId": senderID}).Decode(&connection)
	if err != nil {
		return "pending"
	}
	return "received"
}
