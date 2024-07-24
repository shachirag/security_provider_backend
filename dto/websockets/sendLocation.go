package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendGuardLocationClientToServer struct {
	// ConnectionID string                        `json:"connectionId"`
	Body SendGuardLocationClientToServerBody `json:"body" bson:"body"`
}

type SendGuardLocationClientToServerBody struct {
	// Action  string                           `json:"action"`
	Payload SendGuardLocationClientToServerPayload `json:"payload" bson:"payload"`
}

type SendGuardLocationClientToServerPayload struct {
	BookingId             primitive.ObjectID   `json:"bookingId" bson:"bookingId"`
	RemainingDistanceInKm float64              `json:"remainingDistanceInKm" bson:"remainingDistanceInKm"`
	Heading               float64              `json:"heading" bson:"heading"`
	Location              GuardCurrentLocation `json:"location" bson:"location"`
	DestinationStatus     string               `json:"destinationStatus" bson:"destinationStatus"`
}

type GuardCurrentLocation struct {
	Longitude float64 `json:"longitude" bson:"longitude"`
	Latitude  float64 `json:"latitude" bson:"latitude"`
}

type SendGuardLocationServerToClient struct {
	Coordinates           []float64 `json:"coordinates" bson:"coordinates"`
	Type                  string    `json:"type" bson:"type"`
	RemainingDistanceInKm float64   `json:"remainingDistanceInKm" bson:"remainingDistanceInKm"`
	Heading               float64   `json:"heading" bson:"heading"`
	DestinationStatus     string    `json:"destinationStatus" bson:"destinationStatus"`
}
