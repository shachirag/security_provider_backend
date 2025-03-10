package commonApis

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
	SubType             *string            `json:"subType,omitempty" bson:"subType,omitempty"`
	IsMultipleDays      *bool              `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingDateTime     *time.Time         `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	BookingFromDateTime *time.Time         `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime   *time.Time         `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	TotalAmount         float64            `json:"totalAmount" bson:"totalAmount"`
	Status              string             `json:"status" bson:"status"`
	Guard               *GuardData         `json:"guard,omitempty" bson:"guard,omitempty"`
	GuardType           *string            `json:"guardType,omitempty" bson:"guardType,omitempty"`
	DurationInHour      *int64             `json:"durationInHour,omitempty" bson:"durationInHour,omitempty"`
	DistanceInKm        *float64           `json:"distanceInKm,omitempty" bson:"distanceInKm,omitempty"`
}

type GuardData struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Image     string             `json:"image" bson:"image"`
	Role      string             `json:"role" bson:"role"`
}

type PickupPointResData struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
