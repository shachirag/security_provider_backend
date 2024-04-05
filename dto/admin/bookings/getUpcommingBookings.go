package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetUpcommingBookingsPaginationRes struct {
	Status  bool                                `json:"status"`
	Message string                              `json:"message"`
	Data    UpcommingBookingsPaginationResponse `json:"data"`
}

type UpcommingBookingsPaginationResponse struct {
	Total       int                       `json:"total"`
	PerPage     int                       `json:"perPage"`
	CurrentPage int                       `json:"currentPage"`
	TotalPages  int                       `json:"totalPages"`
	BookingsRes []GetUpcommingBookingsRes `json:"bookings"`
}

type GetUpcommingBookingsRes struct {
	Id                 primitive.ObjectID `json:"id" bson:"id"`
	BookingId          string             `json:"bookingId" bson:"bookingId"`
	Type               string             `json:"type" bson:"type"`
	GuardType          string             `json:"guardType" bson:"guardType"`
	GuardInformation   GuardInformation   `json:"guardInformation" bson:"guardInformation"`
	VehicleInformation VehicleInformation `json:"vehicleInformation" bson:"vehicleInformation"`
	BookingDateTime    time.Time          `json:"bookingDateTime" bson:"bookingDateTime"`
	CustomerName       string             `json:"customerName" bson:"customerName"`
	SubType            string             `json:"subType" bson:"subType"`
}

type GuardInformation struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	Image       string             `json:"image" bson:"image"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type VehicleInformation struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
	Image     string             `json:"image" bson:"image"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}
