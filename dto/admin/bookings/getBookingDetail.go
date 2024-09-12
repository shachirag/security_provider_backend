package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingDetailResDto struct {
	Status   bool                   `json:"status"`
	Message  string                 `json:"message"`
	Customer GetBookingDetailResDto `json:"data"`
}

type GetBookingDetailResDto struct {
	Id                                     primitive.ObjectID                        `json:"id" bson:"_id"`
	Type                                   string                                    `json:"type" bson:"type"`
	GuardType                              string                                    `json:"guardType" bson:"guardType"`
	SubType                                *string                                   `json:"subType,omitempty" bson:"subType,omitempty"`
	TotalAmount                            float64                                   `json:"totalAmount" bson:"totalAmount"`
	Purpose                                string                                    `json:"purpose" bson:"purpose"`
	BookingDateTime                        time.Time                                 `json:"bookingDateTime" bson:"bookingDateTime"`
	Customer                               CustomerInfo                              `json:"customer" bson:"customer"`
	SecurityRideShareLocation              *SecurityRideShareLocation                `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                         *OnSiteLocation                           `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	SecurityGuard                          *SecurityGuardDetails                     `json:"securityGuard,omitempty" bson:"securityGuard,omitempty"`
	VehicleInformation                     *VehicleInfo                              `json:"vehicleInformation,omitempty" bson:"vehicleInformation,omitempty"`
	CustomerFeedback                       *Feedback                                 `json:"customerFeedback,omitempty" bson:"customerFeedback,omitempty"`
	GuardFeedback                          *Feedback                                 `json:"guardFeedback,omitempty" bson:"guardFeedback,omitempty"`
	CancelReason                           *string                                   `json:"cancelReason,omitempty" bson:"cancelReason,omitempty"`
	CancelBy                               *string                                   `json:"cancelBy,omitempty" bson:"cancelBy,omitempty"`
	CancelOn                               *time.Time                                `json:"cancelOn,omitempty" bson:"cancelOn,omitempty"`
	RequiredHour                           *int64                                    `json:"requiredHour,omitempty" bson:"requiredHour,omitempty"`
	GuardCurrentLocation                   *GuardCurrentLocation                     `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
	RemainingDistanceInKm                  *float64                                  `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	Heading                                *float64                                  `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
	StreamChannelIds                       *StreamChannelIds                         `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardLastLocationUpdatedTime           *time.Time                                `json:"guardLastLocationUpdatedTime,omitempty" bson:"guardLastLocationUpdatedTime,omitempty"`
	GuardAdminChannelUnreadCounts          GuardAdminChannelUnreadCounts             `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts       CustomerAdminChannelUnreadCounts          `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts       CustomerGuardChannelUnreadCounts          `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	OngoingStatus                          string                                    `json:"ongoingStatus" bson:"ongoingStatus"`
	Status                                 string                                    `json:"status" bson:"status"`
}

type GuardAdminChannelUnreadCounts struct {
	AdminUnreadCounts         int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	GuardUnreadCounts         int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	AdminLocationUnreadCounts int64 `json:"adminLocationUnreadCounts" bson:"adminLocationUnreadCounts"`
}

type CustomerGuardChannelUnreadCounts struct {
	GuardUnreadCounts    int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type CustomerAdminChannelUnreadCounts struct {
	AdminUnreadCounts    int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type StreamChannelIds struct {
	CustomerAdminChannelId string `json:"customerAdminChannelId" bson:"customerAdminChannelId"`
	GuardAdminChannelId    string `json:"guardAdminChannelId" bson:"guardAdminChannelId"`
	CustomerGuardChannelId string `json:"customerGuardChannelId" bson:"customerGuardChannelId"`
}

type GuardLocationToPickupLocationPolylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type GuardCurrentLocation struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
}

type SecurityRideShareLocation struct {
	PickUp    PickUp      `json:"pickUp"`
	Drop      Drop        `json:"drop"`
	Polylines []PolyLines `json:"polylines"`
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

type CustomerInfo struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Name        string             `json:"name"`
	Email       string             `json:"email"`
	Image       string             `json:"image"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type VehicleInfo struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
}

type OnSiteLocation struct {
	Site                   SiteAddress               `json:"site" bson:"site"`
	WillGuardLeaveProperty WillGuardLeavePropertyRes `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
	Polylines              []PolyLines               `json:"polyLines" bson:"polyLines"`
}

type SiteAddress struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	SiteAddress string    `json:"siteAddress" vson:"siteAddress"`
}

type PolyLines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type WillGuardLeavePropertyRes struct {
	Status         bool                 `json:"status"`
	OtherLocations *[]OtherLocationsRes `json:"otherLocations,omitempty"`
}

type OtherLocationsRes struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	Address     string    `json:"address" vson:"siteAddress"`
}

type SecurityGuardDetails struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	Email       string             `json:"email" bson:"email"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}

type AddnewRouteReqDto struct {
	ChannelId string      `json:"channelId" bson:"channelId"`
	PolyLines []PolyLines `json:"polyLines" bson:"polyLines"`
}

type AddnewRouteResDto struct {
	Status  bool               `json:"status"`
	Message string             `json:"message"`
	Id      primitive.ObjectID `json:"id"`
}
