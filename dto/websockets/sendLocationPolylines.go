package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendPolylinesClientToServer struct {
	// ConnectionID string                        `json:"connectionId"`
	Body SendPolylinesClientToServerBody `json:"body" bson:"body"`
}

type SendPolylinesClientToServerBody struct {
	// Action  string                           `json:"action"`
	Payload SendPolylinesClientToServerPayload `json:"payload" bson:"payload"`
}

type SendPolylinesClientToServerPayload struct {
	BookingId primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	Polylines []Polylines        `json:"polylines" bson:"polylines"`
}

type Polylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type SendPolylinesServerToClient struct {
	Polylines []Polylines `json:"polylines" bson:"polylines"`
}
