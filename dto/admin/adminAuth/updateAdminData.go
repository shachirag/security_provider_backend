package adminAuth

type UpdateAdminReqDto struct {
	FirstName   string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName    string `json:"lastName" form:"lastName" bson:"lastName"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" form:"phoneNumber" bson:"phoneNumber"`
	CountryCode string `json:"countryCode" form:"countryCode" bson:"countryCode"`
	Image       string `json:"image" form:"image" bson:"image"`
}

type UpdateAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
