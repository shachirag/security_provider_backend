package websocket

// import (
// 	"fmt"
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/websockets"
// 	"security_provider_backend/entity"

// 	"security_provider_backend/utils/websocket"

// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // admin message unread count

// func WebsocketMessage(c *fiber.Ctx) error {

// 	// var connData ConnectionData
// 	// if err := json.Unmarshal(c.Body(), &connData); err != nil {
// 	// 	return err
// 	// }

// 	// token := connData.Token
// 	// adminData, err := middlewares.SetWebSocketMiddlewareData(token)
// 	// if err != nil {
// 	// 	c.Status(fiber.StatusInternalServerError).SendString("failed")
// 	// }

// 	var (
// 		data        websockets.SendMessageClientToServer
// 		bookingData entity.BookingWebSocketSubEntity
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).SendString("failed to parse body")
// 	}

// 	fmt.Println(data)

// 	filter := bson.M{
// 		"_id": data.Body.Payload.BookingId,
// 	}

// 	switch data.Body.Payload.ChatRoomType {

// 	case "guardAdminChatRoom":
// 		bookingData, err = fetchBookingData(data.Body.Payload.BookingId, "guardAdminChatRoom")
// 		if err != nil {
// 			bookingData = appendNewMessageToguardAdminChatRoom(data)
// 		} else {
// 			bookingData = appendMessageToguardAdminChatRoom(bookingData, data)
// 		}
// 	case "customerAdminChatRoom":
// 		bookingData, err = fetchBookingData(data.Body.Payload.BookingId, "customerAdminChatRoom")
// 		if err != nil {

// 			bookingData = appendNewMessageToCustomerAdminChatRoom(data)
// 		} else {
// 			bookingData = appendMessageToCustomerAdminChatRoom(bookingData, data)
// 		}
// 	case "customerGuardChatRoom":
// 		bookingData, err = fetchBookingData(data.Body.Payload.BookingId, "customerGuardChatRoom")
// 		if err != nil {
// 			bookingData = appendNewMessageToCustomerGuardChatRoom(data)
// 		} else {
// 			bookingData = appendMessageToCustomerGuardChatRoom(bookingData, data)
// 		}
// 	default:
// 		return c.Status(fiber.StatusBadRequest).SendString("unrecognized chat room type")
// 	}

// 	bookingUpdate := bson.M{
// 		"$set": bson.M{
// 			getChatRoomField(data.Body.Payload.ChatRoomType): getChatRoomData(bookingData, data.Body.Payload.ChatRoomType),
// 		},
// 	}

// 	updateResult, err := database.GetCollection("booking").UpdateOne(ctx, filter, bookingUpdate)
// 	if err != nil {
// 		c.Status(fiber.StatusInternalServerError).SendString("failed")
// 	}

// 	if updateResult.ModifiedCount == 0 {
// 		c.Status(fiber.StatusInternalServerError).SendString("failed")
// 	}

// 	bookingFilter := bson.M{}

// 	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).SendString("failed to find bookings")
// 	}
// 	defer cursor.Close(ctx)

// 	var totalAdminUnreadMessages int32
// 	var totalAdminUnreadLocations int32

// 	for cursor.Next(ctx) {
// 		var bookingData entity.BookingEntity
// 		if err := cursor.Decode(&bookingData); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).SendString("failed to decode booking data")
// 		}

// 		if bookingData.Chat.CustomerAdminChatRoom != nil {
// 			totalAdminUnreadMessages += bookingData.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.CustomerAdminChatRoom.AdminPendingMessaegs
// 		}
// 		if bookingData.Chat.GuardAdminChatRoom != nil {
// 			totalAdminUnreadMessages += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs + bookingData.Chat.GuardAdminChatRoom.AdminPendingMessaegs
// 			totalAdminUnreadLocations += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations + bookingData.Chat.GuardAdminChatRoom.AdminTotalPendingLocations
// 		}
// 	}

// 	if err := cursor.Err(); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).SendString("cursor error while iterating through bookings")
// 	}

// 	response := AdminUnreadCountResponse{
// 		AdminTotalUnreadCount:          totalAdminUnreadMessages,
// 		AdminTotalUnreadLocationsCount: totalAdminUnreadLocations,
// 	}

// 	adminId, err := GetAdminId()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).SendString("failed to get admin Id")
// 	}

// 	adminObjId, err := primitive.ObjectIDFromHex(adminId)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).SendString("failed to covet obj Id")
// 	}

// 	websocket.SendWebsocketChatData(data)

// 	switch data.Body.Payload.ChatRoomType {
// 	case "guardAdminChatRoom":
// 		websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, true, false)
// 	case "customerAdminChatRoom":
// 		websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, false, true)
// 	case "customerGuardChatRoom":
// 		websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, true, true)
// 	}

// 	websocket.SendWebsocketAdminCountData(adminObjId, response)

// 	return c.Status(fiber.StatusOK).SendString("success")
// 	// send message -  client to server
// 	// model
// 	// customer - admin - admin connection
// 	// - datbase insert - status - pending, recieved
// 	// - unread client count
// 	// status update single message  - client to server
// 	// status - read -status, unread down
// 	// customer to admin message
// 	//model
// }

// // message event server to client
// // model message - model

// func getChatRoomField(chatRoomType string) string {
// 	switch chatRoomType {
// 	case "guardAdminChatRoom":
// 		return "chat.guardAdminChatRoom"
// 	case "customerAdminChatRoom":
// 		return "chat.customerAdminChatRoom"
// 	case "customerGuardChatRoom":
// 		return "chat.customerGuardChatRoom"
// 	default:
// 		return ""
// 	}
// }

// func getChatRoomData(bookingData entity.BookingWebSocketSubEntity, chatRoomType string) interface{} {
// 	switch chatRoomType {
// 	case "guardAdminChatRoom":
// 		return bookingData.Chat.GuardAdminChatRoom
// 	case "customerAdminChatRoom":
// 		return bookingData.Chat.CustomerAdminChatRoom
// 	case "customerGuardChatRoom":
// 		return bookingData.Chat.CustomerGuardChatRoom
// 	default:
// 		return nil
// 	}
// }

// func GetAdminId() (string, error) {
// 	var admin struct {
// 		ID string `bson:"_id"`
// 	}

// 	err := database.GetCollection("admin").FindOne(ctx, bson.M{}).Decode(&admin)
// 	if err != nil {
// 		return "", fmt.Errorf("failed to find admin: %v", err)
// 	}
// 	return admin.ID, nil
// }

// func getMessageStatus(senderID primitive.ObjectID) string {
// 	var connection entity.WebsocketConnectionEntity
// 	err := database.GetCollection("websocketConnection").FindOne(ctx, bson.M{"roleId": senderID}).Decode(&connection)
// 	if err != nil {
// 		return "pending"
// 	}
// 	return "received"
// }

// func appendMessageToCustomerGuardChatRoom(existingData entity.BookingWebSocketSubEntity, messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.CustomerGuardChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	existingData.Chat.CustomerGuardChatRoom.Messages = append(existingData.Chat.CustomerGuardChatRoom.Messages, newMessage)

// 	var customerTotalUnreadMessages int32
// 	var guardTotalUnreadMessages int32
// 	var guardPendingMessages int32
// 	var customerPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "guard" {
// 			guardPendingMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerPendingMessages++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "guard" {
// 			guardTotalUnreadMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerTotalUnreadMessages++
// 		}
// 	}
// 	existingData.Chat.CustomerGuardChatRoom.GuardTotalUnreadMessaegs += guardTotalUnreadMessages
// 	existingData.Chat.CustomerGuardChatRoom.CustomerTotalUnreadMessaegs += customerTotalUnreadMessages
// 	existingData.Chat.CustomerGuardChatRoom.CustomerPendingMessaegs += customerPendingMessages
// 	existingData.Chat.CustomerGuardChatRoom.GuardPendingMessaegs += customerPendingMessages
// 	return existingData
// }

// func appendMessageToCustomerAdminChatRoom(existingData entity.BookingWebSocketSubEntity, messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.CustomerAdminChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	existingData.Chat.CustomerAdminChatRoom.Messages = append(existingData.Chat.CustomerAdminChatRoom.Messages, newMessage)

// 	var customerTotalUnreadMessages int32
// 	var adminTotalUnreadMessages int32
// 	var customerPendingMessages int32
// 	var adminPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminPendingMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerPendingMessages++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminTotalUnreadMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerTotalUnreadMessages++
// 		}
// 	}

// 	existingData.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs += adminTotalUnreadMessages
// 	existingData.Chat.CustomerAdminChatRoom.AdminPendingMessaegs += adminPendingMessages
// 	existingData.Chat.CustomerAdminChatRoom.CustomerTotalUnreadMessaegs += customerTotalUnreadMessages
// 	existingData.Chat.CustomerAdminChatRoom.CustomerPendingMessaegs += customerPendingMessages
// 	return existingData
// }

// func appendMessageToguardAdminChatRoom(existingData entity.BookingWebSocketSubEntity, messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.GuardAdminChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	existingData.Chat.GuardAdminChatRoom.Messages = append(existingData.Chat.GuardAdminChatRoom.Messages, newMessage)

// 	var guardTotalUnreadMessages int32
// 	var adminTotalUnreadMessages int32
// 	var guardPendingMessages int32
// 	var adminPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminPendingMessages++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardPendingMessages++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminTotalUnreadMessages++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardTotalUnreadMessages++
// 		}
// 	}

// 	existingData.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs += adminTotalUnreadMessages
// 	existingData.Chat.GuardAdminChatRoom.AdminPendingMessaegs += adminPendingMessages
// 	existingData.Chat.GuardAdminChatRoom.GuardTotalUnreadMessaegs += guardTotalUnreadMessages
// 	existingData.Chat.GuardAdminChatRoom.GuardPendingMessaegs += guardPendingMessages

// 	return existingData
// }

// func fetchBookingData(bookingID primitive.ObjectID, chatRoomType string) (entity.BookingWebSocketSubEntity, error) {
// 	var bookingData entity.BookingWebSocketSubEntity

// 	filter := bson.M{
// 		"_id":                  bookingID,
// 		"chat." + chatRoomType: bson.M{"$exists": true},
// 	}

// 	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&bookingData)
// 	if err != nil {
// 		return entity.BookingWebSocketSubEntity{}, err
// 	}

// 	return bookingData, nil
// }

// func appendNewMessageToCustomerGuardChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.CustomerGuardChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	var guardTotalUnreadMessages int32
// 	var customerTotalUnreadMessages int32
// 	var guardPendingMessages int32
// 	var customerPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "customer" {
// 			customerPendingMessages++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardPendingMessages++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "customer" {
// 			customerPendingMessages++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardTotalUnreadMessages++
// 		}
// 	}

// 	return entity.BookingWebSocketSubEntity{
// 		Chat: entity.ChatSubEntity{
// 			CustomerGuardChatRoom: &entity.CustomerGuardChatRoomChatSubEntity{
// 				Messages:                    []entity.CustomerGuardChatRoomMessagesChatSubEntity{newMessage},
// 				CustomerTotalUnreadMessaegs: customerTotalUnreadMessages,
// 				CustomerPendingMessaegs:     customerPendingMessages,
// 				GuardTotalUnreadMessaegs:    guardTotalUnreadMessages,
// 				GuardPendingMessaegs:        guardPendingMessages,
// 			},
// 		},
// 	}
// }

// func appendNewMessageToCustomerAdminChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.CustomerAdminChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	var customerTotalUnreadMessages int32
// 	var adminTotalUnreadMessages int32
// 	var adminPendingMessages int32
// 	var customerPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminPendingMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerPendingMessages++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminTotalUnreadMessages++
// 		} else if newMessage.SendTo.Role == "customer" {
// 			customerTotalUnreadMessages++
// 		}
// 	}

// 	return entity.BookingWebSocketSubEntity{
// 		Chat: entity.ChatSubEntity{
// 			CustomerAdminChatRoom: &entity.CustomerAdminChatRoomChatSubEntity{
// 				Messages:                    []entity.CustomerAdminChatRoomMessagesChatSubEntity{newMessage},
// 				AdminTotalUnreadMessaegs:    adminTotalUnreadMessages,
// 				AdminPendingMessaegs:        adminPendingMessages,
// 				CustomerPendingMessaegs:     customerPendingMessages,
// 				CustomerTotalUnreadMessaegs: customerTotalUnreadMessages,
// 			},
// 		},
// 	}
// }

// func appendNewMessageToguardAdminChatRoom(messageData websockets.SendMessageClientToServer) entity.BookingWebSocketSubEntity {
// 	newMessage := entity.GuardAdminChatRoomMessagesChatSubEntity{
// 		Id:        primitive.NewObjectID(),
// 		Type:      messageData.Body.Payload.MessageType,
// 		CreatedAt: time.Now().UTC(),
// 		Message:   messageData.Body.Payload.Message,
// 		SendBy: entity.SendByChatSubEntity{
// 			Id:   messageData.Body.Payload.SendBy.Id,
// 			Role: messageData.Body.Payload.SendBy.Role,
// 		},
// 		SendTo: entity.SendToChatSubEntity{
// 			Id:     messageData.Body.Payload.SendTo.Id,
// 			Role:   messageData.Body.Payload.SendTo.Role,
// 			Status: getMessageStatus(messageData.Body.Payload.SendTo.Id),
// 		},
// 	}

// 	var guardTotalUnreadMessages int32
// 	var adminTotalUnreadMessages int32
// 	// var adminTotalPendingLocations int32
// 	// var guardTotalPendingLocations int32
// 	// var guardTotalUnreadLocations int32
// 	// var adminTotalUnreadLocations int32
// 	var guardPendingMessages int32
// 	var adminPendingMessages int32

// 	switch newMessage.SendTo.Status {
// 	case "pending":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminPendingMessages++
// 			// adminTotalPendingLocations++
// 			// adminTotalUnreadLocations++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardPendingMessages++
// 			// guardTotalPendingLocations++
// 		}
// 	case "received":
// 		if newMessage.SendTo.Role == "admin" {
// 			adminTotalUnreadMessages++
// 		} else if newMessage.SendTo.Role == "guard" {
// 			guardTotalUnreadMessages++
// 		}
// 	}

// 	return entity.BookingWebSocketSubEntity{
// 		Chat: entity.ChatSubEntity{
// 			GuardAdminChatRoom: &entity.GuardAdminChatRoomChatSubEntity{
// 				Messages:                   []entity.GuardAdminChatRoomMessagesChatSubEntity{newMessage},
// 				GuardTotalUnreadMessaegs:   guardTotalUnreadMessages,
// 				GuardPendingMessaegs:       guardPendingMessages,
// 				AdminTotalPendingLocations: 0,
// 				AdminTotalUnreadLocations:  0,
// 				GuardTotalPendingLocations: 0,
// 				GuardTotalUnreadLocations:  0,
// 				AdminTotalUnreadMessaegs:   adminTotalUnreadMessages,
// 				AdminPendingMessaegs:       adminPendingMessages,
// 			},
// 		},
// 	}
// }
