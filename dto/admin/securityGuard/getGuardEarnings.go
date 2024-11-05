package securityGuard

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GuardEarningBookingRes struct {
	Status  bool                      `json:"status"`
	Message string                    `json:"message"`
	Data    GetGuardEarningBookingRes `json:"data"`
}

type GetGuardEarningBookingRes struct {
	Counts            Counts              `json:"counts" bson:"counts"`
	CompletedBookings []CompletedBookings `json:"completedBookings" bson:"completedBookings"`
}

type CompletedBookings struct {
	Id                 primitive.ObjectID `json:"id" bson:"id"`
	BookingId          string             `json:"bookingId" bson:"bookingId"`
	VehicleInformation []VehicleInformation `json:"vehicleInformation" bson:"vehicleInformation"`
	Customer           Customer           `json:"customer" bson:"customer"`
	CompletedOn        time.Time          `json:"completedOn" bson:"completedOn"`
	Earnings           float64            `json:"earnings" bson:"earnings"`
	Status             string             `json:"status" bson:"status"`
}

type Counts struct {
	TotalEarnings     float64 `json:"totalEarnings" bson:"totalEarnings"`
	BookingsCompleted int64   `json:"bookingsCompleted" bson:"bookingsCompleted"`
	BookingsAssigned  int64   `json:"bookingsAssigned" bson:"bookingsAssigned"`
}

type VehicleInformation struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	AssetNumber string             `json:"assetNumber" bson:"assetNumber"`
	Image       string             `json:"image" bson:"image"`
	Role        string             `json:"image" bson:"role"`
}

type Customer struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}
