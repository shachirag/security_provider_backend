package onsiteProtection

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetBookingsPaginationRes struct {
	Status  bool                       `json:"status"`
	Message string                     `json:"message"`
	Data    BookingsPaginationResponse `json:"data"`
}

type BookingsPaginationResponse struct {
	Total       int              `json:"total"`
	PerPage     int              `json:"perPage"`
	CurrentPage int              `json:"currentPage"`
	TotalPages  int              `json:"totalPages"`
	BookingsRes []GetBookingsRes `json:"bookings"`
}

type GetBookingsRes struct {
	Id                  primitive.ObjectID `json:"id" bson:"id"`
	Type                string             `json:"type" bson:"type"`
	GuardType           string             `json:"guardType" bson:"guardType"`
	SubType             *string            `json:"subType,omitempty" bson:"subType,omitempty"`
	IsMultipleDays      *bool              `json:"isMultipleDays,omitempty" bson:"isMultipleDays,omitempty"`
	BookingDateTime     *time.Time         `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	BookingFromDateTime *time.Time         `json:"bookingFromDateTime,omitempty" bson:"bookingFromDateTime,omitempty"`
	BookingToDateTime   *time.Time         `json:"bookingToDateTime,omitempty" bson:"bookingToDateTime,omitempty"`
	TotalAmount         float64            `json:"totalAmount" bson:"totalAmount"`
	Status              string             `json:"status" bson:"status"`
	DurationInHour      int64              `json:"durationInHour" bson:"durationInHour"`
	DistanceInKm        float64            `json:"distanceInKm" bson:"distanceInKm"`
	SiteLocationName    string             `json:"siteLocationName" bson:"siteLocationName"`
}
