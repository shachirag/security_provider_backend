package customerAuth

type UpdateCustomerReqDto struct {
	Name        string `json:"name" form:"name" bson:"name"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" form:"phoneNumber" bson:"phoneNumber"`
	CountryCode string `json:"countryCode" form:"countryCode" bson:"countryCode"`
	Image       string `json:"image" form:"image" bson:"image"`
}

type UpdateCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
