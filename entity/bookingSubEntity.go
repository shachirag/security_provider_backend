package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingWebSocketSubEntity struct {
	Chat ChatSubEntity `json:"chat" bson:"chat"`
}

type ChatSubEntity struct {
	CustomerGuardChatRoom *CustomerGuardChatRoomChatSubEntity `json:"customerGuardChatRoom,omitempty" bson:"customerGuardChatRoom,omitempty"`
	CustomerAdminChatRoom *CustomerAdminChatRoomChatSubEntity `json:"customerAdminChatRoom,omitempty" bson:"customerAdminChatRoom,omitempty"`
	GuardAdminChatRoom    *GuardAdminChatRoomChatSubEntity    `json:"guardAdminChatRoom,omitempty" bson:"guardAdminChatRoom,omitempty"`
}

type GuardAdminChatRoomChatSubEntity struct {
	Messages                   []GuardAdminChatRoomMessagesChatSubEntity `json:"messages" bson:"messages"`
	GuardTotalUnreadMessaegs   int32                                     `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
	AdminTotalUnreadMessaegs   int32                                     `json:"adminTotalUnreadMessages" bson:"adminTotalUnreadMessages"`
	AdminPendingMessaegs       int32                                     `json:"adminPendingMessaegs" bson:"adminPendingMessaegs"`
	GuardPendingMessaegs       int32                                     `json:"guardPendingMessaegs" bson:"guardPendingMessaegs"`
	AdminTotalPendingLocations int32                                     `json:"adminTotalPendingLocations" bson:"adminTotalPendingLocations"`
	AdminTotalUnreadLocations  int32                                     `json:"adminTotalUnreadLocations" bson:"adminTotalUnreadLocations"`
	GuardTotalUnreadLocations  int32                                     `json:"guardTotalUnreadLocations" bson:"guardTotalUnreadLocations"`
	GuardTotalPendingLocations int32                                     `json:"guardTotalPendingLocations" bson:"guardTotalPendingLocations"`
}

type CustomerAdminChatRoomChatSubEntity struct {
	Messages                    []CustomerAdminChatRoomMessagesChatSubEntity `json:"messages" bson:"messages"`
	CustomerTotalUnreadMessaegs int32                                        `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
	CustomerPendingMessaegs     int32                                        `json:"customerPendingMessaegs" bson:"customerPendingMessaegs"`
	AdminTotalUnreadMessaegs    int32                                        `json:"adminTotalUnreadMessages" bson:"adminTotalUnreadMessages"`
	AdminPendingMessaegs        int32                                        `json:"adminPendingMessaegs" bson:"adminPendingMessaegs"`
}

type CustomerGuardChatRoomChatSubEntity struct {
	Messages                    []CustomerGuardChatRoomMessagesChatSubEntity `json:"messages" bson:"messages"`
	CustomerTotalUnreadMessaegs int32                                        `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
	CustomerPendingMessaegs     int32                                        `json:"customerPendingMessaegs" bson:"customerPendingMessaegs"`
	GuardPendingMessaegs        int32                                        `json:"guardPendingMessaegs" bson:"guardPendingMessaegs"`
	GuardTotalUnreadMessaegs    int32                                        `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
}

type CustomerGuardChatRoomMessagesChatSubEntity struct {
	Id        primitive.ObjectID  `json:"id"`
	Type      string              `json:"type" bson:"type"`
	Message   string              `json:"message" bson:"message"`
	CreatedAt time.Time           `json:"createdAt" bson:"createdAt"`
	SendBy    SendByChatSubEntity `json:"sendBy" bson:"sendBy"`
	SendTo    SendToChatSubEntity `json:"sendTo" bson:"sendTo"`
}

type GuardAdminChatRoomMessagesChatSubEntity struct {
	Id        primitive.ObjectID  `json:"id"`
	Type      string              `json:"type" bson:"type"`
	Message   string              `json:"message" bson:"message"`
	CreatedAt time.Time           `json:"createdAt" bson:"createdAt"`
	SendBy    SendByChatSubEntity `json:"sendBy" bson:"sendBy"`
	SendTo    SendToChatSubEntity `json:"sendTo" bson:"sendTo"`
}

type CustomerAdminChatRoomMessagesChatSubEntity struct {
	Id        primitive.ObjectID  `json:"id"`
	Type      string              `json:"type" bson:"type"`
	Message   string              `json:"message" bson:"message"`
	CreatedAt time.Time           `json:"createdAt" bson:"createdAt"`
	SendBy    SendByChatSubEntity `json:"sendBy" bson:"sendBy"`
	SendTo    SendToChatSubEntity `json:"sendTo" bson:"sendTo"`
}

type SendByChatSubEntity struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type SendToChatSubEntity struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Role   string             `json:"role" bson:"role"`
	Status string             `json:"status" bson:"status"`
}
