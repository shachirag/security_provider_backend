package commonApis

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CheckBookinStatusRes struct {
	Status           bool                `json:"status"`
	Message          string              `json:"message"`
	IsOngoingBooking bool                `json:"isOngoingBooking"`
	OngoingStatus    string              `json:"ongoingStatus"`
	PaymentStatus    *string             `json:"paymentStatus" bson:"paymentStatus"`
	BookingId        *primitive.ObjectID `json:"bookingId" bson:"bookingId"`
}

type EndMainTimerOrStartExtraTimeReqDto struct {
	Type           string          `json:"type" bson:"type"`
	StopExtraTimer *StopExtraTimer `json:"stopExtraTimer" bson:"stopExtraTimer"`
}

type StopExtraTimer struct {
	ExtraTimeInMinutes int64 `json:"extraTimeInMinutes" bson:"extraTimeInMinutes"`
}

type EndMainTimerOrStartExtraTimeResDto struct {
	Status            bool    `json:"status"`
	Message           string  `json:"message"`
	TotalExtraCharges float64 `json:"totalExtraCharges"`
}
