package guardAuthorization

type UpdateGuardReqDto struct {
	FirstName   string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName    string `json:"lastName" form:"lastName" bson:"lastName"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" form:"phoneNumber" bson:"phoneNumber"`
	CountryCode string `json:"countryCode" form:"countryCode" bson:"countryCode"`
	OldImage    string `json:"oldImage" form:"oldImage" bson:"oldImage"`
}

type UpdateGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type LogoutGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
