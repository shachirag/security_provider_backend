package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GuardCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    Data   `json:"data"`
}

type Data struct {
	Customer CustomerRes `json:"customer"`
	Guard    GuardRes    `json:"guard"`
}

type CustomerRes struct {
	Id                  primitive.ObjectID `json:"id"`
	Type                string             `json:"type"`
	Name                string             `json:"name"`
	Image               string             `json:"image"`
	ChatRoomType        string             `json:"chatRoomType"`
	TotalUnreadMessages int32              `json:"totalUnreadMessages"`
}

type GuardRes struct {
	Id                  primitive.ObjectID `json:"id"`
	Type                string             `json:"type"`
	Image               string             `json:"image"`
	FirstName           string             `json:"firstName"`
	LastName            string             `json:"lastName"`
	ChatRoomType        string             `json:"chatRoomType"`
	TotalUnreadMessages int32              `json:"totalUnreadMessages"`
}

type ChatRes struct {
	Status  bool     `json:"status"`
	Message string   `json:"message"`
	Data    ChatData `json:"data"`
}

type ChatData struct {
	Messages                 []Messages `json:"messages" bson:"messages"`
	AdminTotalUnreadMessages int32      `json:"adminTotalUnreadMessages" bson:"adminTotalUnreadMessages"`
}

type Messages struct {
	Id        primitive.ObjectID `json:"id"`
	Type      string             `json:"type" bson:"type"`
	Message   string             `json:"message" bson:"message"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	SendBy    SendBy             `json:"sendBy" bson:"sendBy"`
	SendTo    SendTo             `json:"sendTo" bson:"sendTo"`
}

type SendBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type SendTo struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Role   string             `json:"role" bson:"role"`
	Status string             `json:"status" bson:"status"`
}
