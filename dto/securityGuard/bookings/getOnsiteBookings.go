package guardBookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OnsiteBookingResData struct {
	Status  bool                  `json:"status"`
	Message string                `json:"message"`
	Data    []GetOnsiteBookingRes `json:"data"`
}

type GetOnsiteBookingRes struct {
	Id              primitive.ObjectID `json:"id" bson:"id"`
	Type            string             `json:"type" bson:"type"`
	GuardType       string             `json:"guardType" bson:"guardType"`
	BookingDateTime time.Time          `json:"bookingDateTime" bson:"bookingDateTime"`
	TotalAmount     float64            `json:"totalAmount" bson:"totalAmount"`
	Status          string             `json:"status" bson:"status"`
	Customer        CustomerData       `json:"customer" bson:"customer"`
}

type CustomerData struct {
	Id    primitive.ObjectID `json:"id" bson:"id"`
	Name  string             `json:"name" bson:"name"`
	Image string             `json:"image" bson:"image"`
}
