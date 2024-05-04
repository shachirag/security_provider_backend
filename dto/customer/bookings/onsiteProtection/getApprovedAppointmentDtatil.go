package onsiteProtection

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingDetailResDto struct {
	Status   bool                   `json:"status"`
	Message  string                 `json:"message"`
	Customer GetBookingDetailResDto `json:"data"`
}

type GetBookingDetailResDto struct {
	Id                        primitive.ObjectID         `json:"id" bson:"_id"`
	Type                      string                     `json:"type" bson:"type"`
	GuardType                 string                     `json:"guardType" bson:"guardType"`
	TotalAmount               float64                    `json:"totalAmount" bson:"totalAmount"`
	SecurityRideShareLocation *SecurityRideShareLocation `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation            *OnSiteLocation            `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	SecurityGuard             SecurityGuardDetails       `json:"securityGuard" bson:"securityGuard"`
	SubType                   *string                    `json:"subType,omitempty" bson:"subType,omitempt"`
	CustomerAdminChatRoom     *CustomerAdminChatRoom     `json:"customerAdminChatRoom" bson:"customerAdminChatRoom"`
	CustomerGuradChatRoom     *CustomerGuradChatRoom     `json:"customerGuradChatRoom" bson:"customerGuradChatRoom"`
}

type CustomerAdminChatRoom struct {
	CustomerTotalUnreadMessages int32 `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
}

type CustomerGuradChatRoom struct {
	CustomerTotalUnreadMessages int32 `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
}

type SecurityRideShareLocation struct {
	PickUp string `json:"pickUp"`
	Drop   string `json:"drop"`
}

type OnSiteLocation struct {
	Site                   string                    `json:"site" bson:"site"`
	WillGuardLeaveProperty WillGuardLeavePropertyRes `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
}

type WillGuardLeavePropertyRes struct {
	Status         bool                 `json:"status"`
	OtherLocations *[]OtherLocationsRes `json:"otherLocations,omitempty"`
}

type OtherLocationsRes struct {
	Address string `json:"address"`
}

type SecurityGuardDetails struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}
