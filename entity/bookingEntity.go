package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingEntity struct {
	Id                      primitive.ObjectID       `json:"id" bson:"_id"`
	CustomerId              primitive.ObjectID       `json:"customerId" bson:"customerId"`
	Type                    string                   `json:"type" bson:"type"`
	Status                  string                   `json:"status" bson:"status"`
	PaymentStatus           string                   `json:"paymentStatus" bson:"paymentStatus"`
	Reason                  string                   `json:"reason" bson:"reason"`
	BookingId               string                   `json:"bookingId" bson:"bookingId"`
	Price                   Price                    `json:"price" bson:"price"`
	GuardType               string                   `json:"guardType" bson:"guardType"`
	DateTime                time.Time                `json:"dateTime" bson:"dateTime"`
	GuardVechileInformation *GuardVechileInformation `json:"guardVechileInformation,omitempty" bson:"guardVechileInformation,omitempty"`
	HowMuchTime             *HowMuchTime             `json:"howMuchTime,omitempty" bson:"howMuchTime,omitempty"`
	Destinations            *[]Destinations          `json:"destinations,omitempty" bson:"destinations,omitempty"`
	SubType                 *string                  `json:"subType,omitempty" bson:"subType,omitempty"`
	WillGuardLeaveProperty  *bool                    `json:"willGuardLeaveProperty,omitempty" bson:"willGuardLeaveProperty,omitempty"`
	PolyLines               *[]PolyLines             `json:"polyLines,omitempty" bson:"polyLines,omitempty"`
	Location                *Location                `json:"location,omitempty" bson:"location,omitempty"`
	CreatedAt               time.Time                `json:"createdAt" bson:"createdAt"`
	UpdatedAt               time.Time                `json:"updatedAt" bson:"updatedAt"`
}

type Location struct {
	PickUpPoint      LocationPoint `json:"pickUpPoint" bson:"pickUpPoint"`
	DestinationPoint LocationPoint `json:"destinationPoint" bson:"destinationPoint"`
}

type LocationPoint struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type Destinations struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type GuardVechileInformation struct {
	GuardId   primitive.ObjectID `json:"guardId" bson:"guardId"`
	VehicleId primitive.ObjectID `json:"vehicleId" bson:"vehicleId"`
}

type Price struct {
	TotalAmount float64 `json:"totalAmount" bson:"totalAmount"`
}

type HowMuchTime struct {
	Hour  int64   `json:"hour" bson:"hour"`
	Price float64 `json:"price" bson:"price"`
}

type PolyLines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}
