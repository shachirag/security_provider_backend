package customerAuth

type (
	CustomerReqDto struct {
		Email       string `json:"email" bson:"email"`
		DialCode    string `json:"dialCode" bson:"dialCode"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	}
	SignupResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)

type SignupVerifyOtpReqDto struct {
	Name        string     `json:"name" bson:"name"`
	Email       string     `json:"email" bson:"email"`
	DialCode    string     `json:"dialCode" bson:"dialCode"`
	PhoneNumber string     `json:"phoneNumber" bson:"phoneNumber"`
	CountryCode string     `json:"countryCode" bson:"countryCode"`
	Password    string     `json:"password" bson:"password"`
	EnteredOTP  string     `json:"otp" bson:"otp"`
	DeviceInfo  DeviceInfo `json:"deviceInfo" bson:"deviceInfo"`
}

type DeviceInfo struct {
	Token string `json:"token"`
	Type  string `json:"type"`
}

type SignupVerifyOtpResDto struct {
	Status        bool           `json:"status"`
	Message       string         `json:"message"`
	Token         string         `json:"token"`
	Customer      CustomerResDto `json:"data"`
}
