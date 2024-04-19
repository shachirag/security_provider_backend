package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendMessageClientToServer struct {
	ConnectionID string                        `json:"connectionId"`
	Body         SendMessageClientToServerBody `json:"body" bson:"body"`
}

type SendMessageClientToServerBody struct {
	Action  string                           `json:"action"`
	Payload SendMessageClientToServerPayload `json:"payload" bson:"payload"`
}

type SendMessageClientToServerPayload struct {
	BookingId    primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	MessageType  string             `json:"messageType" bson:"messageType"`
	ChatRoomType string             `json:"chatRoomType" bson:"chatRoomType"`
	Message      string             `json:"message" bson:"message"`
	SendBy       SendBy             `json:"sendBy" bson:"sendBy"`
	SendTo       SendTo             `json:"sendTo" bson:"sendTo"`
}

type SendBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type SendTo struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

//ChatRoomType- customerAdminChatRoom, guardAdminChatRoom, customerGuardChatRoom
//messagetype- location,message
