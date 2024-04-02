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
	Id              primitive.ObjectID `json:"id" bson:"id"`
	Type            string             `json:"type" bson:"type"`
	GuardType       string             `json:"guardType" bson:"guardType"`
	BookingDateTime time.Time          `json:"bookingDateTime" bson:"bookingDateTime"`
	TotalAmount     float64            `json:"totalAmount" bson:"totalAmount"`
	Status          string             `json:"status" bson:"status"`
	Image           string             `json:"image" bson:"image"`
	Name            string             `json:"name" bson:"name"`
}
