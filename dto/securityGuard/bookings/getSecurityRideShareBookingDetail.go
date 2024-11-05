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
	Id                               primitive.ObjectID               `json:"id" bson:"_id"`
	Type                             string                           `json:"type" bson:"type"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	Customer                         CustomerData                     `json:"customer" bson:"customer"`
	DurationInHour                   int64                            `json:"durationInHour" bson:"durationInHour"`
	VehicleDetails                   []VehicleDetails                   `json:"vehicleDetails" bson:"vehicleDetails"`
	GuardDetails                     []GuardDetails                     `json:"guardDetails" bson:"guardDetails"`
	SecurityRideShareLocation        SecurityRideShareLocation        `json:"location" bson:"location"`
	BookingId                        string                           `json:"bookingId" bson:"bookingId"`
	Review                           *Review                          `json:"review" bson:"review"`
	CancelReason                     *string                          `json:"cancelReason,omitempty" bson:"cancelReason,omitempty"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardPhoneNumber                 PhoneNumber                      `json:"guardPhoneNumber" bson:"guardPhoneNumber"`
	AdminNumber                      PhoneNumber                      `json:"adminNumber" bson:"adminNumber"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"CustomerGuardChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
}

type Review struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Description string             `json:"description" bson:"description"`
	Rating      float64            `json:"rating" bson:"rating"`
}

type SecurityRideShareLocation struct {
	PickUp PickUp `json:"pickUp"`
	Drop   Drop   `json:"drop"`
}

type PickUp struct {
	Coordinates   []float64 `json:"coordinates" bson:"coordinates"`
	Type          string    `json:"type" vson:"type"`
	PickupAddress string    `json:"pickupAddress" vson:"pickupAddress"`
}

type Drop struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	DropAddress string    `json:"dropAddress"`
}
