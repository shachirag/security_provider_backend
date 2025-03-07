package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendTwoNotificationResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type SendTwoNotificationReqDto struct {
	NotificationType string             `json:"notificationType"`
	BookingId        primitive.ObjectID `json:"bookingId"`
}
