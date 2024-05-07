package guardBookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OnsiteBookingResData struct {
	Status  bool                         `json:"status"`
	Message string                       `json:"message"`
	Data    []GetSecurityGuardBookingRes `json:"data"`
}

type GuradAdminChatRoom struct {
	GuardTotalUnreadMessages int32 `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
	GuardPendingMessaeges    int32 `json:"guardPendingMessaeges" bson:"guardPendingMessaeges"`
}

type CustomerGuradChatRoom struct {
	GuardTotalUnreadMessages int32 `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
	GuardPendingMessaeges    int32 `json:"guardPendingMessaeges" bson:"guardPendingMessaeges"`
}

type CustomerData struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Image string             `json:"image" bson:"image"`
}
