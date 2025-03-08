package onsiteProtection

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetApprovedBookingsPaginationRes struct {
	Status  bool                       `json:"status"`
	Message string                     `json:"message"`
	Data    ApprovedPaginationResponse `json:"data"`
}

type ApprovedPaginationResponse struct {
	Total       int                      `json:"total"`
	PerPage     int                      `json:"perPage"`
	CurrentPage int                      `json:"currentPage"`
	TotalPages  int                      `json:"totalPages"`
	BookingsRes []GetApprovedBookingsRes `json:"bookings"`
}

type GetApprovedBookingsRes struct {
	Id                               primitive.ObjectID               `json:"id" bson:"id"`
	Type                             string                           `json:"type" bson:"type"`
	BookingId                        string                           `json:"bookingId" bson:"bookingId"`
	GuardType                        string                           `json:"guardType" bson:"guardType"`
	BookingDateTime                  *time.Time                       `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	IsMultipleDays                   *bool                            `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingFromDateTime              *time.Time                       `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime                *time.Time                       `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	DurationInHour                   *int64                           `json:"durationInHour,omitempty" bson:"durationInHour,omitempty"`
	DistanceInKm                     float64                          `json:"distanceInKm" bson:"distanceInKm"`
	TotalAmount                      float64                          `json:"totalAmount" bson:"totalAmount"`
	IsAcceptRoute                    bool                             `json:"isAcceptRoute" bson:"isAcceptRoute"`
	Status                           string                           `json:"status" bson:"status"`
	OngoingStatus                    string                           `json:"ongoingStatus" bson:"ongoingStatus"`
	SecurityGuard                    SecurityGuard                    `json:"securityGuard" bson:"securityGuard"`
	SubType                          *string                          `json:"subType,omitempty" bson:"subType,omitempty"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	Assist                           *Assist                          `json:"assist,omitempty" bson:"assist,omitempty"`
	BookingTimerMain                 *BookingTimerMain                `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
}

type Assist struct {
	Status             string  `json:"status" bson:"status"`
	TotalMinutes       int64   `json:"totalMinutes" bson:"totalMinutes"`
	LastTimerStartTime string  `json:"lastTimerStartTime" bson:"lastTimerStartTime"`
	TotalCost          float64 `json:"totalCost" bson:"totalCost"`
}

type SecurityGuard struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	Image     string             `json:"image" bson:"image"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Role      string             `json:"role" bson:"role"`
}
