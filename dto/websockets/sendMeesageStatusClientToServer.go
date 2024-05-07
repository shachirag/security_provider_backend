package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendMessageStatusClientToServer struct {
	Body SendMessageStatusClientToServerBody `json:"body" bson:"body"`
}

type SendMessageStatusClientToServerBody struct {
	Payload SendMessageStatusClientToServerPayload `json:"payload" bson:"payload"`
}

type SendMessageStatusClientToServerPayload struct {
	BookingId    primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	Status       string             `json:"status" bson:"status"`
	SendByRole   string             `json:"sendByRole" bson:"sendByRole"`
	ChatRoomType string             `json:"chatRoomType" bson:"chatRoomType"`
}
