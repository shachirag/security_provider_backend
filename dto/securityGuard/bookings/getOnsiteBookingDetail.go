package guardBookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OnsiteBookingDetailResDto struct {
	Status  bool                         `json:"status"`
	Message string                       `json:"message"`
	Data    GetOnsiteBookingDetailResDto `json:"data"`
}

type GetOnsiteBookingDetailResDto struct {
	Id                               primitive.ObjectID               `json:"id" bson:"_id"`
	Type                             string                           `json:"type" bson:"type"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	Customer                         CustomerData                     `json:"customer" bson:"customer"`
	DurationInHour                   int64                            `json:"durationInHour" bson:"durationInHour"`
	VehicleDetails                   []VehicleDetails                 `json:"vehicleDetails" bson:"vehicleDetails"`
	GuardDetails                     []GuardDetails                   `json:"guardDetails" bson:"guardDetails"`
	OnSiteLocation                   *OnSiteLocation                  `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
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

type StreamChannelIds struct {
	CustomerAdminChannelId string `json:"customerAdminChannelId" bson:"customerAdminChannelId"`
	GuardAdminChannelId    string `json:"guardAdminChannelId" bson:"guardAdminChannelId"`
	CustomerGuardChannelId string `json:"customerGuardChannelId" bson:"customerGuardChannelId"`
}

type VehicleDetails struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	Name      string             `json:"name" bson:"name"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
	Image     string             `json:"image" bson:"image"`
	Role      string             `json:"role" bson:"role"`
}

type GuardDetails struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Image     string             `json:"image" bson:"image"`
	Role      string             `json:"role" bson:"role"`
}

type OnSiteLocation struct {
	NeededHours            int64                     `json:"neededHours" bson:"neededHours"`
	Site                   Site                      `json:"site" bson:"site"`
	WillGuardLeaveProperty WillGuardLeavePropertyRes `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
}

type Site struct {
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
