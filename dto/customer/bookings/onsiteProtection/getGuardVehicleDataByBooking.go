package onsiteProtection

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingCustomerResDto struct {
	Status  bool                     `json:"status"`
	Message string                   `json:"message"`
	Data    GetGuardDataByBookingRes `json:"data"`
}

type GetGuardDataByBookingRes struct {
	Id                        primitive.ObjectID         `json:"id" bson:"_id"`
	GuardInformation          GuardInformation           `json:"guardInformation" bson:"guardInformation"`
	VehicleInformation        VehicleInformation         `json:"vehicleInformation" bson:"vehicleInformation"`
	SecurityRideShareLocation *SecurityRideShareLocation `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation            *OnSiteLocation            `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                 *Entourage                 `json:"entourage,omitempty" bson:"entourage,omitempty"`
	Polylines                 []Polylines                `json:"polylines" bson:"polylines"`
	Otp                       string                     `json:"otp" bson:"otp"`
	Type                      string                     `json:"type" bson:"type"`
	GuardCurrentLocation      *GuardCurrentLocation      `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
	// RemainingDistanceInKm                  *float64                                  `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	// Heading                                *float64                                  `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
	StreamChannelIds                       *StreamChannelIds                         `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	CustomerPhoneNumber                    PhoneNumber                               `json:"customerPhoneNumber" bson:"customerPhoneNumber"`
	AdminNumber                            PhoneNumber                               `json:"adminNumber" bson:"adminNumber"`
	CustomerAdminChannelUnreadCounts       CustomerAdminChannelUnreadCounts          `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts       CustomerGuardChannelUnreadCounts          `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	Assist                                 *AssistData                               `json:"assist,omitempty" bson:"assist,omitempty"`
	BookingTimerMain                       *BookingTimerMain                         `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
}

type BookingTimerMain struct {
	IsCustomerGivePermissionToEndTrip bool      `json:"isCustomerGivePermissionToEndTrip" bson:"isCustomerGivePermissionToEndTrip"`
	StartTime                         time.Time `json:"startTime" bson:"startTime"`
	Status                            string    `json:"status" bson:"status"`
	// TotalAllotedHoursInHrs            int64       `json:"totalAllotedHoursInHrs" bson:"totalAllotedHoursInHrs"`
	ExtraTimer *ExtraTimer `json:"extraTimer,omitempty" bson:"extraTimer,omitempty"`
}

type ExtraTimer struct {
	ExtraTimeInMinutes       int64     `json:"extraTimeInMinutes" bson:"extraTimeInMinutes"`
	StartTime                time.Time `json:"startTime" bson:"startTime"`
	EndTime                  time.Time `json:"endTime" bson:"endTime"`
	Status                   string    `json:"status" bson:"status"`
	PaymemtStatus            string    `json:"paymemtStatus" bson:"paymemtStatus"`
	TotalPriceAfterExtraTime float64   `json:"totalPriceAfterExtraTime" bson:"totalPriceAfterExtraTime"`
}

type AssistData struct {
	Status             string  `json:"status" bson:"status"`
	TotalMinutes       int64   `json:"totalMinutes" bson:"totalMinutes"`
	PaymentStatus      string  `json:"paymentStatus" bson:"paymentStatus"`
	TotalCost          float64 `json:"totalCost" bson:"totalCost"`
	LastTimerStartTime string  `json:"lastTimerStartTime" bson:"lastTimerStartTime"`
}

type GuardLocationToPickupLocationPolylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type GuardCurrentLocation struct {
	GuardId                      primitive.ObjectID `json:"guardId" bson:"guardId"`
	GuardRole                    string             `json:"guardRole" bson:"guardRole"`
	Coordinates                  []float64          `json:"coordinates" bson:"coordinates"`
	Type                         string             `json:"type" bson:"type"`
	RemainingDistanceInKm        *float64           `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	Heading                      *float64           `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLastLocationUpdatedTime *time.Time         `json:"guardLastLocationUpdatedTime,omitempty" bson:"guardLastLocationUpdatedTime,omitempty"`
}

type GuardInformation struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	Image       string             `json:"image" bson:"image"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Role        string             `json:"role" bson:"role"`
}

type VehicleInformation struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
	Image     string             `json:"image" bson:"image"`
	Role      string             `json:"role" bson:"role"`
}

type Polylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}
