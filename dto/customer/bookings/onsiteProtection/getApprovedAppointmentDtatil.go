package onsiteProtection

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
	Id                               primitive.ObjectID               `json:"id" bson:"_id"`
	Type                             string                           `json:"type" bson:"type"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	SecurityRideShareLocation        *SecurityRideShareLocation       `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                   *OnSiteLocation                  `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                        *Entourage                       `json:"entourage,omitempty" bson:"entourage,omitempty"`
	SecurityGuard                    []SecurityGuardDetails           `json:"securityGuard" bson:"securityGuard"`
	Vehicle                          []Vehicle                        `json:"vehicle" bson:"vehicle"`
	SubType                          *string                          `json:"subType,omitempty" bson:"subType,omitempt"`
	CancelReason                     *string                          `json:"cancelReason,omitempty" bson:"cancelReason,omitempty"`
	Review                           *Review                          `json:"review" bson:"review"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	CustomerPhoneNumber              PhoneNumber                      `json:"customerPhoneNumber" bson:"customerPhoneNumber"`
	GuardMobileNumber                PhoneNumber                      `json:"guardMobileNumber" bson:"	GuardMobileNumber"`
	AdminDetails                     AdminDetails                     `json:"adminDetails" bson:"adminDetails"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
}

type AdminDetails struct {
	FirstName   string      `json:"firstName" bson:"firstName"`
	LastName    string      `json:"lastName" bson:"lastName"`
	Image       string      `json:"image" bson:"image"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
}

type StreamChannelIds struct {
	CustomerAdminChannelId string `json:"customerAdminChannelId" bson:"customerAdminChannelId"`
	GuardAdminChannelId    string `json:"guardAdminChannelId" bson:"guardAdminChannelId"`
	CustomerGuardChannelId string `json:"customerGuardChannelId" bson:"customerGuardChannelId"`
}

type GuardAdminChannelUnreadCounts struct {
	AdminUnreadCounts int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	GuardUnreadCounts int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
}

type CustomerGuardChannelUnreadCounts struct {
	GuardUnreadCounts    int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type CustomerAdminChannelUnreadCounts struct {
	AdminUnreadCounts    int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type Review struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Description string             `json:"description" bson:"description"`
	Rating      float64            `json:"rating" bson:"rating"`
}

type Vehicle struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	AssetNumber string             `json:"carNumber" bson:"carNumber"`
	Image       string             `json:"image" bson:"image"`
	Role        string             `json:"role" bson:"role"`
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

type Entourage struct {
	MoreLocations    []MoreLocations `json:"moreLocations" bson:"moreLocations"`
	AllotedTimeInHrs float64         `json:"allotedHours" bson:"allotedHours"`
}

type MoreLocations struct {
	Coordinates       []float64 `json:"coordinates" bson:"coordinates"`
	Type              string    `json:"type" bson:"type"`
	Address           string    `json:"address" bson:"siteAddress"`
	StayTimeInMinutes int64     `json:"stayTimeInMinutes" bson:"stayTimeInMinutes"`
}

type OnSiteLocation struct {
	NeededHours            int64                     `json:"neededHours" bson:"neededHours"`
	Site                   SiteAddress               `json:"site" bson:"site"`
	WillGuardLeaveProperty WillGuardLeavePropertyRes `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
}

type SiteAddress struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	SiteAddress string    `json:"siteAddress" vson:"siteAddress"`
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

type MoreLocationsRes struct {
	Coordinates       []float64 `json:"coordinates" bson:"coordinates"`
	Type              string    `json:"type" bson:"type"`
	Address           string    `json:"address" bson:"siteAddress"`
	StayTimeInMinutes int64     `json:"stayTimeInMinutes" bson:"stayTimeInMinutes"`
}

type SecurityGuardDetails struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Role        string             `json:"role" bson:"role"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}

type TimerPriceBookingDetailResDto struct {
	Status  bool                             `json:"status"`
	Message string                           `json:"message"`
	Data    GetTimerPriceBookingDetailResDto `json:"data"`
}

type UpdateTimerPaymentResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type GetTimerPriceBookingDetailResDto struct {
	Id                        primitive.ObjectID         `json:"id" bson:"_id"`
	Type                      string                     `json:"type" bson:"type"`
	TotalAmount               float64                    `json:"totalAmount" bson:"totalAmount"`
	SecurityRideShareLocation *SecurityRideShareLocation `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation            *OnSiteLocation            `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                 *Entourage                 `json:"entourage,omitempty" bson:"entourage,omitempty"`
	SubType                   *string                    `json:"subType,omitempty" bson:"subType,omitempt"`
	DurationInHour            *int64                     `json:"durationInHour,omitempty" bson:"durationInHour,omitempty"`
	DistanceInKm              float64                    `json:"distanceInKm" bson:"distanceInKm"`
	TotalPrice                float64                    `json:"totalPrice" bson:"totalPrice"`
	Assist                    *AssistDetail              `json:"assistDetail,omitempty" bson:"assistDetail,omitempty"`
	BookingTimerMain          *BookingTimerMainRemaining `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
}

type BookingTimerMainRemaining struct {
	StartTime time.Time `json:"startTime" bson:"startTime"`
	Status    string    `json:"status" bson:"status"`
	// TotalAllotedHoursInHrs            int64       `json:"totalAllotedHoursInHrs" bson:"totalAllotedHoursInHrs"`
	ExtraTimer *ExtraTimerRemaining `json:"extraTimer,omitempty" bson:"extraTimer,omitempty"`
}

type ExtraTimerRemaining struct {
	ExtraTimeInMinutes       int64   `json:"extraTimeInMinutes" bson:"extraTimeInMinutes"`
	Status                   string  `json:"status" bson:"status"`
	PaymemtStatus            string  `json:"paymemtStatus" bson:"paymemtStatus"`
	TotalPriceAfterExtraTime float64 `json:"totalPriceAfterExtraTime" bson:"totalPriceAfterExtraTime"`
}

type AssistDetail struct {
	TotalPrice     float64 `json:"totalPrice" bson:"totalPrice"`
	PricePerMinute float64 `json:"pricePerMinute" bson:"pricePerMinute"`
	TotalMinutes   int64   `json:"totalMinutes" bson:"totalMinutes"`
}
