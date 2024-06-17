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
	Vehicle                   Vehicle                    `json:"vehicle" bson:"vehicle"`
	SubType                   *string                    `json:"subType,omitempty" bson:"subType,omitempt"`
	CustomerAdminChatRoom     *CustomerAdminChatRoom     `json:"customerAdminChatRoom" bson:"customerAdminChatRoom"`
	CustomerGuradChatRoom     *CustomerGuradChatRoom     `json:"customerGuradChatRoom" bson:"customerGuradChatRoom"`
	CancelReason              *string                    `json:"cancelReason,omitempty" bson:"cancelReason,omitempty"`
	Review                    *Review                    `json:"review" bson:"review"`
}

type Review struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Description string             `json:"description" bson:"description"`
	Rating      float64            `json:"rating" bson:"rating"`
}

type Vehicle struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
	Image     string             `json:"image" bson:"image"`
}

type CustomerAdminChatRoom struct {
	CustomerPendingMessages     int32 `json:"customerPendingMessages" bson:"customerPendingMessages"`
	CustomerTotalUnreadMessages int32 `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
}

type CustomerGuradChatRoom struct {
	CustomerTotalUnreadMessages int32 `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
	CustomerPendingMessages     int32 `json:"customerPendingMessages" bson:"customerPendingMessages"`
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

type OnSiteLocation struct {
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
