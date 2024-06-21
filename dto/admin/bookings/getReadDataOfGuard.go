package bookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendRealGuardData struct {
	ConnectionID string                          `json:"connectionId"`
	Body         SendRealGuardClientToServerBody `json:"body" bson:"body"`
}

type SendRealGuardClientToServerBody struct {
	Payload SendRealGuardClientToServerPayload `json:"payload" bson:"payload"`
}

type SendRealGuardClientToServerPayload struct {
	BookingId primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	Flag      bool               `json:"flag" bson:"flag"`
}
