package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type CheckBookinStatusRes struct {
	Status           bool                `json:"status"`
	Message          string              `json:"message"`
	IsOngoingBooking bool                `json:"isOngoingBooking"`
	OngoingStatus    string              `json:"ongoingStatus"`
	PaymentStatus    *string             `json:"paymentStatus" bson:"paymentStatus"`
	BookingId        *primitive.ObjectID `json:"bookingId" bson:"bookingId"`
}
