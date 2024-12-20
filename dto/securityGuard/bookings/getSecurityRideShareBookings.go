package guardBookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SecurityRideShareBookingResData struct {
	Status  bool                         `json:"status"`
	Message string                       `json:"message"`
	Data    []GetSecurityGuardBookingRes `json:"data"`
}

type GetSecurityGuardBookingRes struct {
	Id                               primitive.ObjectID               `json:"id" bson:"id"`
	Type                             string                           `json:"type" bson:"type"`
	SubType                          *string                          `json:"subType,omitempty" bson:"subType,omitempty"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	OngoingStatus                    string                           `json:"ongoingStatus" bson:"ongoingStatus"`
	IsMultipleDays                   *bool                            `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingDateTime                  *time.Time                       `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	BookingFromDateTime              *time.Time                       `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime                *time.Time                       `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	Status                           string                           `json:"status" bson:"status"`
	Customer                         CustomerData                     `json:"customer" bson:"customer"`
	IsAcceptRoute                    bool                             `json:"isAcceptRoute" bson:"isAcceptRoute"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"CustomerGuardChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	Assist                           *Assist                          `json:"assist" bson:"assist"`
	Emergency                        *Emergency                       `json:"emergency" bson:"emergency"`
	BookingTimerMain                 *BookingTimerMain                `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
	IsOverTime                       bool                             `json:"isOverTime,omitempty" bson:"isOverTime,omitempty"`
	SecurityGuardDetails             *[]SecurityGuardDetails          `json:"securityGuardDetails,omitempty" bson:"securityGuardDetails,omitempty"`
	// IsSendNormalGuardSocket          bool                             `json:"isSendNormalGuardSocket,omitempty" bson:"isSendNormalGuardSocket,omitempty"`
}

type SecurityGuardDetails struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	Email       string             `json:"email" bson:"email"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Role        string             `json:"role" bson:"role"`
}

type Assist struct {
	Status             string `json:"status" bson:"status"`
	TotalMinutes       int64  `json:"totalMinutes" bson:"totalMinutes"`
	LastTimerStartTime string `json:"lastTimerStartTime" bson:"lastTimerStartTime"`
	TimerOtp           string `json:"timerOtp" bson:"timerOtp"`
}

type Emergency struct {
	IsAdminClickOk bool `json:"isAdminClickOk" bson:"isAdminClickOk"`
}
