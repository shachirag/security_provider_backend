package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendMessageServerToClient struct {
	Body         SendMessageServerToClientBody `json:"body" bson:"body"`
	BookingId    primitive.ObjectID            `json:"bookingId" bson:"bookingId"`
	MessageType  string                        `json:"messageType" bson:"messageType"`
	ChatRoomType string                        `json:"chatRoomType" bson:"chatRoomType"`
	Message      string                        `json:"message" bson:"message"`
	SendBy       ServerToClientSendBy          `json:"sendBy" bson:"sendBy"`
	SendTo       ServerToClientSendTo          `json:"sendTo" bson:"sendTo"`
}

type SendMessageServerToClientBody struct {
	Payload SendMessageServerToClientPayload `json:"payload" bson:"payload"`
}

type SendMessageServerToClientPayload struct {
	BookingId    primitive.ObjectID   `json:"bookingId" bson:"bookingId"`
	MessageType  string               `json:"messageType" bson:"messageType"`
	ChatRoomType string               `json:"chatRoomType" bson:"chatRoomType"`
	Message      string               `json:"message" bson:"message"`
	SendBy       ServerToClientSendBy `json:"sendBy" bson:"sendBy"`
	SendTo       ServerToClientSendTo `json:"sendTo" bson:"sendTo"`
}

type ServerToClientSendBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type ServerToClientSendTo struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Role   string             `json:"role" bson:"role"`
	Status string             `json:"status" bson:"status"`
}
