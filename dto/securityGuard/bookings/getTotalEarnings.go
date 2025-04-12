package guardBookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetEarningsDetailResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    GetGuardEarningsDto `json:"data"`
}

type GetGuardEarningsDto struct {
	TotalEarnings               float64                       `json:"totalEarnings"`
	BookingsCompletedByDateWise []BookingsCompletedByDateWise `json:"bookingsCompletedByDateWise"`
}

type BookingsCompletedByDateWise struct {
	Date     string     `json:"date"`
	Bookings []Bookings `json:"bookings"`
}

type Bookings struct {
	Id                   primitive.ObjectID `json:"id"`
	BookingId            string             `json:"bookingId"`
	Type                 string             `json:"type"`
	Amount               float64            `json:"amount"`
	GuardComissionAmount *float64           `json:"guardComissionAmount,omitempty"`
}
