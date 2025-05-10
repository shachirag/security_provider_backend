package streamWebhook

import (
	"context"
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

type Event struct {
	Type        string    `json:"type"`
	ChannelType string    `json:"channel_type"`
	ChannelId   string    `json:"channel_id"`
	Message     Message   `json:"message"`
	Channel     Channel   `json:"channel"`
	Members     []Members `json:"members"`
	User        User      `json:"user"`
}

type Message struct {
	Attachments []Attachments `json:"attachments"`
}

type Attachments struct {
	Type string `json:"type"`
}

type Channel struct {
	Name string `json:"name"`
}

type User struct {
	ID                 string `json:"id"`
	Role               string `json:"role"`
	ChannelUnreadCount int64  `json:"channel_unread_count"`
	TotalUnreadCounts  int64  `json:"total_unread_count"`
}

type Members struct {
	User User `json:"user"`
}

func StreamWebHook(c *fiber.Ctx) error {
	var event Event
	if err := json.Unmarshal(c.Body(), &event); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	fmt.Println(string(c.Body()))

	if event.Type == "message.new" && event.ChannelType == "messaging" {
		if err := updateUserUnreadCounts(event.ChannelId, event.Channel.Name, event.Members, event.Message); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to update unread counts",
			})
		}
	} else if event.Type == "message.read" && event.ChannelType == "messaging" {
		if err := processMessageReadEvent(event.ChannelId, event.User); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to process message read event",
			})
		}
	}

	return c.Status(200).JSON(adminAuth.LoginAdminResDto{
		Status:  true,
		Message: "Success",
	})
}

func updateUserUnreadCounts(channelId string, channelName string, members []Members, message Message) error {

	filter := bson.M{}
	switch channelName {
	case "Guard-Admin Channel":
		filter = bson.M{
			"streamChannelIds.guardAdminChannel.guardAdminChannelId": channelId,
			"isDeleted": false,
		}
	case "Customer-Guard Channel":
		filter = bson.M{
			"streamChannelIds.customerGuardChannel.customerGuardChannelId": channelId,
			"isDeleted": false,
		}
	case "Customer-Admin Channel":
		filter = bson.M{
			"streamChannelIds.customerAdminChannel.customerAdminChannelId": channelId,
			"isDeleted": false,
		}
	default:
		return fmt.Errorf("unknown channel name: %s", channelName)
	}
	fmt.Println("97")
	var bookingData entity.BookingEntity
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&bookingData)
	if err != nil {
		return fmt.Errorf("failed to find booking document: %w", err)
	}

	isLocationAttachment := false
	if len(message.Attachments) > 0 && message.Attachments[0].Type == "location" {
		isLocationAttachment = true
	}
	fmt.Println("108")

	for _, member := range members {
		update := bson.M{}
		switch channelName {
		case "Guard-Admin Channel":
			if member.User.Role == "guard" {
				update = bson.M{"$set": bson.M{"streamChannelIds.guardAdminChannel.guardUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
			} else if member.User.Role == "admin" {
				fmt.Println("admin")

				if isLocationAttachment {
					fmt.Println("118")

					update = bson.M{
						"$inc": bson.M{
							"streamChannelIds.guardAdminChannel.adminLocationUnreadCounts": 1,
						},
						"$set": bson.M{
							"updatedAt": time.Now().UTC(),
						},
					}
				} else {
					fmt.Println("131")
					update = bson.M{"$set": bson.M{"streamChannelIds.guardAdminChannel.adminUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
				}
			}
			fmt.Println("135")

		case "Customer-Guard Channel":
			switch member.User.Role {
			case "guard":
				update = bson.M{"$set": bson.M{"streamChannelIds.customerGuardChannel.guardUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
			case "user":
				update = bson.M{"$set": bson.M{"streamChannelIds.customerGuardChannel.customerUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
			}
		case "Customer-Admin Channel":
			switch member.User.Role {
			case "admin":
				update = bson.M{"$set": bson.M{"streamChannelIds.customerAdminChannel.adminUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
			case "user":
				update = bson.M{"$set": bson.M{"streamChannelIds.customerAdminChannel.customerUnreadCounts": member.User.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
			}
		default:
			return fmt.Errorf("unknown channel name: %s", channelName)
		}

		session, err := database.GetMongoClient().StartSession()
		if err != nil {
			return fmt.Errorf("failed to create session")
		}

		defer session.EndSession(ctx)

		callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
			switch member.User.Role {
			case "admin":
				if err := updateUnreadCount(sessCtx, "admin", member.User.ID, member.User.Role, member.User.TotalUnreadCounts, isLocationAttachment, false, 0); err != nil {
					return nil, err
				}
			case "guard":
				if err := updateUnreadCount(sessCtx, "securityGuard", member.User.ID, member.User.Role, member.User.TotalUnreadCounts, false, false, 0); err != nil {
					return nil, err
				}
			case "user":
				if err := updateUnreadCount(sessCtx, "customer", member.User.ID, member.User.Role, member.User.TotalUnreadCounts, false, false, 0); err != nil {
					return nil, err
				}
			}

			abc, _ := json.Marshal(update)
			fmt.Println(string(abc))
			fmt.Println("130")

			_, err := database.GetCollection("booking").UpdateOne(sessCtx, filter, update)
			if err != nil {
				return nil, fmt.Errorf("failed to update unread counts in booking document: %w", err)
			}

			return nil, nil
		}

		_, err = session.WithTransaction(ctx, callback)
		if err != nil {
			return fmt.Errorf("failed to end session")
		}
	}
	websocket.SendWebsocketBookingData(bookingData.Id, true, true, true)

	return nil
}

func processMessageReadEvent(channelId string, user User) error {

	filter := bson.M{
		"$or": []bson.M{
			{"streamChannelIds.customerAdminChannel.customerAdminChannelId": channelId},
			{"streamChannelIds.guardAdminChannel.guardAdminChannelId": channelId},
			{"streamChannelIds.customerGuardChannel.customerGuardChannelId": channelId},
		},
		"isDeleted": false,
	}

	var bookingData entity.BookingEntity
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&bookingData)
	if err != nil {
		return fmt.Errorf("failed to find booking document: %w", err)
	}

	update := bson.M{}
	if bookingData.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId == channelId {
		if user.Role == "user" {
			update = bson.M{"$set": bson.M{"streamChannelIds.customerAdminChannel.customerUnreadCounts": user.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
		} else if user.Role == "admin" {
			update = bson.M{"$set": bson.M{"streamChannelIds.customerAdminChannel.adminUnreadCounts": user.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
		}
	} else if bookingData.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId == channelId {
		if user.Role == "guard" {
			update = bson.M{"$set": bson.M{"streamChannelIds.guardAdminChannel.guardUnreadCounts": user.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
		} else if user.Role == "admin" {
			update = bson.M{"$set": bson.M{
				"streamChannelIds.guardAdminChannel.adminUnreadCounts":         user.ChannelUnreadCount,
				"streamChannelIds.guardAdminChannel.adminLocationUnreadCounts": user.ChannelUnreadCount,
				"updatedAt": time.Now().UTC(),
			},
			}
		}
	} else if bookingData.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId == channelId {
		if user.Role == "guard" {
			update = bson.M{"$set": bson.M{"streamChannelIds.customerGuardChannel.guardUnreadCounts": user.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
		} else if user.Role == "user" {
			update = bson.M{"$set": bson.M{"streamChannelIds.customerGuardChannel.customerUnreadCounts": user.ChannelUnreadCount, "updatedAt": time.Now().UTC()}}
		}
	} else {
		return fmt.Errorf("unknown channel name")
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return fmt.Errorf("failed to create session")
	}

	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		_, err = database.GetCollection("booking").UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, fmt.Errorf("failed to update unread counts in booking document: %w", err)
		}

		var locationUnreadCount int32
		if bookingData.StreamChannelIds != nil && bookingData.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
			locationUnreadCount = *bookingData.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
		}

		switch user.Role {
		case "admin":
			isLocationMessagesRead := locationUnreadCount > 0
			if err := updateUnreadCount(sessCtx, "admin", user.ID, user.Role, user.TotalUnreadCounts, false, isLocationMessagesRead, locationUnreadCount); err != nil {
				return nil, err
			}
		case "guard":
			if err := updateUnreadCount(sessCtx, "securityGuard", user.ID, user.Role, user.TotalUnreadCounts, false, false, 0); err != nil {
				return nil, err
			}
		case "user":
			if err := updateUnreadCount(sessCtx, "customer", user.ID, user.Role, user.TotalUnreadCounts, false, false, 0); err != nil {
				return nil, err
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return fmt.Errorf("failed to end session")
	}

	websocket.SendWebsocketBookingData(bookingData.Id, true, true, true)

	return nil
}

func updateUnreadCount(sessCtx context.Context, collection string, userID string, role string, unreadCount int64, isLocationAttachment bool, isLocationMesaagesRead bool, locationUnreadCounts int32) error {
	objId, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	filter := bson.M{"_id": objId}
	update := bson.M{}
	// fmt.Println("unreadCount", unreadCount)
	if role == "admin" {
		var admin entity.AdminEntity
		err = database.GetCollection("admin").FindOne(ctx, bson.M{"_id": objId}).Decode(&admin)
		if err != nil {
			return fmt.Errorf("failed to get admin: %w", err)
		}
		if isLocationMesaagesRead {
			update["$set"] = bson.M{"totalLocationUnreadCounts": (int32(admin.TotalLocationUnreadCounts) - locationUnreadCounts)}
		} else if isLocationAttachment {
			update["$inc"] = bson.M{"totalLocationUnreadCounts": 1}
		} else {
			update["$set"] = bson.M{"totalUnreadCounts": unreadCount}
		}
	} else {
		update["$set"] = bson.M{"totalUnreadCounts": unreadCount}
	}

	// abc, _ := json.Marshal(filter)
	// fmt.Println("filter", string(abc))

	// abd, _ := json.Marshal(update)
	// fmt.Println("update", string(abd))

	updateResult, err := database.GetCollection(collection).UpdateOne(sessCtx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update unread count: %w", err)
	}

	if updateResult.ModifiedCount > 0 && role == "admin" {
		// fmt.Println("modifiedCounts", updateResult.ModifiedCount)

		var admin entity.AdminEntity
		err = database.GetCollection("admin").FindOne(ctx, bson.M{"_id": objId}).Decode(&admin)
		if err != nil {
			return fmt.Errorf("failed to get admin: %w", err)
		}
		websocket.SendWebsocketAdminUnreadCountsData(objId, unreadCount, admin.TotalLocationUnreadCounts)
	}

	return nil
}
