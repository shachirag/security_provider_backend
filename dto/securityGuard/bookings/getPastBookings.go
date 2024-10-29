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
	Id                  primitive.ObjectID `json:"id" bson:"id"`
	Type                string             `json:"type" bson:"type"`
	BookingDateTime     *time.Time         `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	IsMultipleDays      *bool              `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingFromDateTime *time.Time         `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime   *time.Time         `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	TotalAmount         float64            `json:"totalAmount" bson:"totalAmount"`
	Status              string             `json:"status" bson:"status"`
	Customer            CustomerData       `json:"customer" bson:"customer"`
}

type PickupPointResData struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
