package guardBookings

type CancelBookingReqDto struct {
	CancelReason string `json:"cancelReason" bson:"cancelReason"`
}

type CancelBookingResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
