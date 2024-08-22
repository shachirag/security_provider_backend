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
	BookingDateTime                  time.Time                        `json:"bookingDateTime" bson:"bookingDateTime"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	Status                           string                           `json:"status" bson:"status"`
	Customer                         CustomerData                     `json:"customer" bson:"customer"`
	IsAcceptRoute                    bool                             `json:"isAcceptRoute" bson:"isAcceptRoute"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"CustomerGuardChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	Assist                           *Assist                          `json:"assist" bson:"assist"`
}

type Assist struct {
	TimerOtp string `json:"timerOtp" bson:"timerOtp"`
}
