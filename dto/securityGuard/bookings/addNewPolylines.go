package guardBookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type SendPolylinesReqDto struct {
	BookingId primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	Polylines []Polylines        `json:"polylines" bson:"polylines"`
}

type PolylinesResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type AcceptRouteReqDto struct {
	PolyLineId primitive.ObjectID `json:"polyLineId" bson:"polyLineId"`
}

type AcceptRouteResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
