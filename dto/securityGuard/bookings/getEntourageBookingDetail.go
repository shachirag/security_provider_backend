package guardBookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EntourageBookingDetailResDto struct {
	Status  bool                            `json:"status"`
	Message string                          `json:"message"`
	Data    GetEntourageBookingDetailResDto `json:"data"`
}

type GetEntourageBookingDetailResDto struct {
	Id                               primitive.ObjectID               `json:"id" bson:"_id"`
	Type                             string                           `json:"type" bson:"type"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	Customer                         CustomerData                     `json:"customer" bson:"customer"`
	VehicleDetails                   []VehicleDetails                 `json:"vehicleDetails" bson:"vehicleDetails"`
	GuardDetails                     []GuardDetails                   `json:"guardDetails" bson:"guardDetails"`
	Entourage                        *Entourage                       `json:"entourage,omitempty" bson:"entourage,omitempty"`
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

type Entourage struct {
	AllottedHours float64           `json:"allottedHours" bson:"allottedHours"`
	MoreLocations []MoreLocations `json:"moreLocations" bson:"moreLocations"`
}

type MoreLocations struct {
	Coordinates       []float64 `json:"coordinates" bson:"coordinates"`
	Type              string    `json:"type" bson:"type"`
	Address           string    `json:"address" bson:"siteAddress"`
	StayTimeInMinutes int64     `json:"stayTimeInMinutes" bson:"stayTimeInMinutes"`
}
