package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetCompletedBookingsPaginationRes struct {
	Status  bool                                `json:"status"`
	Message string                              `json:"message"`
	Data    CompletedBookingsPaginationResponse `json:"data"`
}

type CompletedBookingsPaginationResponse struct {
	Total       int             `json:"total"`
	PerPage     int             `json:"perPage"`
	CurrentPage int             `json:"currentPage"`
	TotalPages  int             `json:"totalPages"`
	BookingsRes []GetBookingRes `json:"bookings"`
}

type GetCompletedBookingsRes struct {
	Id                 primitive.ObjectID `json:"id" bson:"id"`
	BookingId          string             `json:"bookingId" bson:"bookingId"`
	GuardInformation   GuardInformation   `json:"guardInformation" bson:"guardInformation"`
	VehicleInformation VehicleInformation `json:"vehicleInformation" bson:"vehicleInformation"`
	CompletedOn        time.Time          `json:"completedOn" bson:"completedOn"`
	CustomerName       string             `json:"customerName" bson:"customerName"`
}
