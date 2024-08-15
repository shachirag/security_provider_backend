package guardBookings

type VerifyOtpForBookingReqDto struct {
	EnteredOTP string `json:"otp" bson:"otp"`
}

type VerifyOtpForBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type VerifyTimerOtpForBookingReqDto struct {
	EnteredOTP string `json:"otp" bson:"otp"`
}

type VerifyTimerOtpForBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EndTimeForBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
