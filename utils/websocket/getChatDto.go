// package websocket

// import (
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/admin/bookings"
// 	"security_provider_backend/entity"

// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func GetChatDto(bookingId primitive.ObjectID, messageType string) *bookings.ChatData {
// 	var booking entity.BookingEntity

// 	filter := bson.M{
// 		"_id": bookingId,
// 	}

// 	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
// 	if err != nil {
// 		return nil
// 	}

// 	var messages []bookings.Messages

// 	switch messageType {
// 	case "Guard":
// 		messages = ConvertGuardAdminMessagesToBookingsMessages(booking.Chat.GuardAdminChatRoom.Messages)
// 	case "Customer":
// 		messages = ConvertCustomerAdminMessagesToBookingsMessages(booking.Chat.CustomerAdminChatRoom.Messages)
// 	default:
// 		return nil
// 	}

// 	chatObj := bookings.ChatData{
// 		Messages:                 messages,
// 		AdminTotalUnreadMessages: 0,
// 	}

// 	return &chatObj
// }

// func ConvertGuardAdminMessagesToBookingsMessages(messages []entity.GuardAdminChatRoomMessages) []bookings.Messages {
// 	var convertedMessages []bookings.Messages
// 	for _, message := range messages {
// 		status := message.SendTo.Status
// 		if message.SendTo.Role == "admin" {
// 			status = "viewed"
// 		}
// 		convertedMessage := bookings.Messages{
// 			Id:        message.Id,
// 			Type:      message.Type,
// 			Message:   message.Message,
// 			CreatedAt: message.CreatedAt,
// 			SendBy: bookings.SendBy{
// 				Id:   message.SendBy.Id,
// 				Role: message.SendBy.Role,
// 			},
// 			SendTo: bookings.SendTo{
// 				Id:     message.SendTo.Id,
// 				Role:   message.SendTo.Role,
// 				Status: status,
// 			},
// 		}
// 		convertedMessages = append(convertedMessages, convertedMessage)
// 	}
// 	return convertedMessages
// }

// func ConvertCustomerAdminMessagesToBookingsMessages(messages []entity.CustomerAdminChatRoomMessages) []bookings.Messages {
// 	var convertedMessages []bookings.Messages
// 	for _, message := range messages {
// 		status := message.SendTo.Status
// 		if message.SendTo.Role == "admin" {
// 			status = "viewed"
// 		}
// 		convertedMessage := bookings.Messages{
// 			Id:        message.Id,
// 			Type:      message.Type,
// 			Message:   message.Message,
// 			CreatedAt: message.CreatedAt,
// 			SendBy: bookings.SendBy{
// 				Id:   message.SendBy.Id,
// 				Role: message.SendBy.Role,
// 			},
// 			SendTo: bookings.SendTo{
// 				Id:     message.SendTo.Id,
// 				Role:   message.SendTo.Role,
// 				Status: status,
// 			},
// 		}
// 		convertedMessages = append(convertedMessages, convertedMessage)
// 	}
// 	return convertedMessages
// }

package websocket

import (
	"security_provider_backend/database"
	"time"
	// "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/dto/websockets"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetChatDto(data websockets.SendMessageClientToServer) *websockets.SendMessageServerToClient {
	var booking entity.BookingEntity

	filter := bson.M{
		"_id": data.Body.Payload.BookingId,
	}

	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return nil
	}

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

// func ConvertGuardAdminMessagesToBookingsMessages(messages []entity.GuardAdminChatRoomMessages) []bookings.Messages {
// 	var convertedMessages []bookings.Messages
// 	for _, message := range messages {
// 		status := message.SendTo.Status
// 		if message.SendTo.Role == "admin" {
// 			status = "viewed"
// 		}
// 		convertedMessage := bookings.Messages{
// 			Id:        message.Id,
// 			Type:      message.Type,
// 			Message:   message.Message,
// 			CreatedAt: message.CreatedAt,
// 			SendBy: bookings.SendBy{
// 				Id:   message.SendBy.Id,
// 				Role: message.SendBy.Role,
// 			},
// 			SendTo: bookings.SendTo{
// 				Id:     message.SendTo.Id,
// 				Role:   message.SendTo.Role,
// 				Status: status,
// 			},
// 		}
// 		convertedMessages = append(convertedMessages, convertedMessage)
// 	}
// 	return convertedMessages
// }

// func ConvertCustomerAdminMessagesToBookingsMessages(messages []entity.CustomerAdminChatRoomMessages) []bookings.Messages {
// 	var convertedMessages []bookings.Messages
// 	for _, message := range messages {
// 		status := message.SendTo.Status
// 		if message.SendTo.Role == "admin" {
// 			status = "viewed"
// 		}
// 		convertedMessage := bookings.Messages{
// 			Id:        message.Id,
// 			Type:      message.Type,
// 			Message:   message.Message,
// 			CreatedAt: message.CreatedAt,
// 			SendBy: bookings.SendBy{
// 				Id:   message.SendBy.Id,
// 				Role: message.SendBy.Role,
// 			},
// 			SendTo: bookings.SendTo{
// 				Id:     message.SendTo.Id,
// 				Role:   message.SendTo.Role,
// 				Status: status,
// 			},
// 		}
// 		convertedMessages = append(convertedMessages, convertedMessage)
// 	}
// 	return convertedMessages
// }
