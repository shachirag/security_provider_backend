package guardBookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SecurityRideShareBookingDetailResDto struct {
	Status  bool                                    `json:"status"`
	Message string                                  `json:"message"`
	Data    GetSecurityRideShareBookingDetailResDto `json:"data"`
}

type GetSecurityRideShareBookingDetailResDto struct {
	Id                        primitive.ObjectID        `json:"id" bson:"_id"`
	Type                      string                    `json:"type" bson:"type"`
	GuardType                 string                    `json:"guardType" bson:"guardType"`
	TotalAmount               float64                   `json:"totalAmount" bson:"totalAmount"`
	Customer                  CustomerData              `json:"customer" bson:"customer"`
	DurationInHour            int64                     `json:"durationInHour" bson:"durationInHour"`
	VehicleDetails            VehicleDetails            `json:"vehicleDetails" bson:"vehicleDetails"`
	GuardDetails              GuardDetails              `json:"guardDetails" bson:"guardDetails"`
	SecurityRideShareLocation SecurityRideShareLocation `json:"location" bson:"location"`
	BookingId                 string                    `json:"bookingId" bson:"bookingId"`
	GuradAdminChatRoom        GuradAdminChatRoom        `json:"guradAdminChatRoom" bson:"guradAdminChatRoom"`
	CustomerGuradChatRoom     CustomerGuradChatRoom     `json:"customerGuradChatRoom" bson:"customerGuradChatRoom"`
}

type SecurityRideShareLocation struct {
	PickUp string `json:"pickUp"`
	Drop   string `json:"drop"`
}
