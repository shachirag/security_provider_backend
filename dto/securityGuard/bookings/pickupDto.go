package guardBookings

type PickupDetailResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type PickupArrivedDetailReqDto struct {
	Otp string `json:"otp"`
}
