package commonApis

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatRes struct {
	Status  bool     `json:"status"`
	Message string   `json:"message"`
	Data    ChatData `json:"data"`
}

type ChatData struct {
	Messages                    []Messages `json:"messages" bson:"messages"`
	CustomerTotalUnreadMessages int32      `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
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
