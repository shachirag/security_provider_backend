package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingRes struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    []GetBookingRes `json:"data"`
}

type GetBookingRes struct {
	Id                                     primitive.ObjectID                        `json:"id" bson:"id"`
	BookingId                              string                                    `json:"bookingId" bson:"bookingId"`
	IsNeedMultipleGuard                    bool                                      `json:"isNeedMultipleGuard,omitempty" bson:"isNeedMultipleGuard,omitempty"`
	BookingGroupId                         *string                                   `json:"bookingGroupId,omitempty" bson:"bookingGroupId,omitempty"`
	Type                                   string                                    `json:"type" bson:"type"`
	GuardType                              string                                    `json:"guardType" bson:"guardType"`
	GuardInformation                       *GuardInformation                         `json:"guardInformation,omitempty" bson:"guardInformation,omitempty"`
	VehicleInformation                     *VehicleInformation                       `json:"vehicleInformation,omitempty" bson:"vehicleInformation,omitempty"`
	AllGuards                              *[]AllGuards                              `json:"allGuards,omitempty" bson:"allGuards,omitempty"`
	AllVehicles                            *[]AllVehicles                            `json:"allVehicles,omitempty" bson:"allVehicles,omitempty"`
	IsMultipleDays                         *bool                                     `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingDateTime                        *time.Time                                `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	BookingFromDateTime                    *time.Time                                `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime                      *time.Time                                `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	TotalAmount                            *float64                                  `json:"totalAmount,omitempty" bson:"totalAmount,omitempty"`
	IsAcceptRoute                          bool                                      `json:"isAcceptRoute" bson:"isAcceptRoute"`
	SecurityRideShareLocation              *SecurityRideShareLocation                `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                         *OnSiteLocation                           `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                              *Entourage                                `json:"entourage,omitempty" bson:"entourage,omitempty"`
	Customer                               Customer                                  `json:"customer" bson:"customer"`
	SubType                                *string                                   `json:"subType,omitempty" bson:"subType,omitempty"`
	BookedOn                               time.Time                                 `json:"bookedOn,omitempty" bson:"bookedOn,omitempty"`
	OngoingStatus                          *string                                   `json:"ongoingStatus,omitempty" bson:"ongoingStatus,omitempty"`
	CompletedOn                            *time.Time                                `json:"completedOn,omitempty" bson:"completedOn,omitempty"`
	Status                                 string                                    `json:"status" bson:"status"`
	CancelBy                               *string                                   `json:"cancelBy,omitempty" bson:"cancelBy,omitempty"`
	StreamChannelIds                       *StreamChannelIds                         `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardAdminChannelUnreadCounts          GuardAdminChannelUnreadCounts             `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts       CustomerAdminChannelUnreadCounts          `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts       CustomerGuardChannelUnreadCounts          `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	AllActiveEmergencyToastsRes            []AllActiveEmergencyToastsRes             `json:"alAllActiveEmergencyToastsReslActiveEmergencyToastsRes"`
	GuardCurrentLocation                   *[]GuardCurrentLocation                   `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
}

type Feedback struct {
	Rating      float64 `json:"rating" bson:"rating"`
	Description string  `json:"description" bson:"description"`
}

type Customer struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GuardInformation struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	Image       string             `json:"image" bson:"image"`
	Role        string             `json:"role" bson:"role"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type AllGuards struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Image     string             `json:"image" bson:"image"`
	Role      string             `json:"role" bson:"role"`
}

type VehicleInformation struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	AssetNumber string             `json:"assetNumber" bson:"assetNumber"`
	Image       string             `json:"image" bson:"image"`
	Name        string             `json:"name" bson:"name"`
	Role        string             `json:"role" bson:"role"`
}

type AllVehicles struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	AssetNumber string             `json:"assetNumber" bson:"assetNumber"`
	Image       string             `json:"image" bson:"image"`
	Name        string             `json:"name" bson:"name"`
	Role        string             `json:"role" bson:"role"`
}

type GetRealTimeData struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
