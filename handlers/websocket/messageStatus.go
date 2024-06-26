package websocket

// import (
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/websockets"
// 	"security_provider_backend/utils/websocket"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// func WebsocketMessageStatus(c *fiber.Ctx) error {
// 	var data websockets.SendMessageStatusClientToServer

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).SendString("failed to parse body")
// 	}

// 	filter := bson.M{"_id": data.Body.Payload.BookingId}

// 	updateStatusField := ""
// 	switch data.Body.Payload.ChatRoomType {
// 	case "guardAdminChatRoom":
// 		updateStatusField = "chat.guardAdminChatRoom.messages.$[elem].status"
// 	case "customerAdminChatRoom":
// 		updateStatusField = "chat.customerAdminChatRoom.messages.$[elem].status"
// 	case "customerGuardChatRoom":
// 		updateStatusField = "chat.customerGuardChatRoom.messages.$[elem].status"
// 	default:
// 		return c.Status(fiber.StatusBadRequest).SendString("unrecognized chat room type")
// 	}

// 	update := bson.M{}

// 	if data.Body.Payload.Status == "viewed" {
// 		update["$set"] = bson.M{updateStatusField: "viewed"}
// 		arrayFilters := options.ArrayFilters{
// 			Filters: []interface{}{
// 				bson.M{"elem.status": bson.M{"$in": []string{"pending", "received"}}},
// 			},
// 		}
// 		opts := options.UpdateOptions{
// 			ArrayFilters: &arrayFilters,
// 		}
// 		updateResult, err := database.GetCollection("booking").UpdateOne(ctx, filter, update, &opts)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
// 		}

// 		if updateResult.ModifiedCount == 0 {
// 			return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
// 		}

// 		switch data.Body.Payload.ChatRoomType {
// 		case "guardAdminChatRoom":
// 			if data.Body.Payload.SendByRole == "guard" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, false, false)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, true, false)
// 			}
// 		case "customerAdminChatRoom":
// 			if data.Body.Payload.SendByRole == "admin" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, false, true)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, false, false)
// 			}
// 		case "customerGuardChatRoom":
// 			if data.Body.Payload.SendByRole == "customer" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, true, false)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, false, true)
// 			}
// 		}

// 		return c.Status(fiber.StatusOK).SendString("message status updated successfully")
// 	} else {
// 		update["$set"] = bson.M{updateStatusField: data.Body.Payload.Status}
// 		arrayFilters := options.ArrayFilters{
// 			Filters: []interface{}{
// 				bson.M{"elem.status": "pending"},
// 			},
// 		}
// 		opts := options.UpdateOptions{
// 			ArrayFilters: &arrayFilters,
// 		}
// 		updateResult, err := database.GetCollection("booking").UpdateOne(ctx, filter, update, &opts)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
// 		}

// 		if updateResult.ModifiedCount == 0 {
// 			return c.Status(fiber.StatusInternalServerError).SendString("failed to update message status")
// 		}

// 		switch data.Body.Payload.ChatRoomType {
// 		case "guardAdminChatRoom":
// 			if data.Body.Payload.SendByRole == "guard" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, false, false)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, true, false)
// 			}
// 		case "customerAdminChatRoom":
// 			if data.Body.Payload.SendByRole == "admin" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, false, true)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, true, false, false)
// 			}
// 		case "customerGuardChatRoom":
// 			if data.Body.Payload.SendByRole == "customer" {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, true, false)
// 			} else {
// 				websocket.SendWebsocketBookingData(data.Body.Payload.BookingId, false, false, true)
// 			}
// 		}

// 		return c.Status(fiber.StatusOK).SendString("message status updated successfully")
// 	}

// }
