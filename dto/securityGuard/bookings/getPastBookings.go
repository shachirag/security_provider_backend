package guardBookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PastBookingResData struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    []GetPastBookingRes `json:"data"`
}

type GetPastBookingRes struct {
	Id              primitive.ObjectID `json:"id" bson:"id"`
	Type            string             `json:"type" bson:"type"`
	BookingDateTime time.Time          `json:"bookingDateTime" bson:"bookingDateTime"`
	TotalAmount     float64            `json:"totalAmount" bson:"totalAmount"`
	Status          string             `json:"status" bson:"status"`
	Customer        CustomerData       `json:"customer" bson:"customer"`
}

type PickupPointResData struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
