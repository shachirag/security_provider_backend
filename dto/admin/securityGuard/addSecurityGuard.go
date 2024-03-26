package securityGuard

type AddSecurityGuardReqDto struct {
	FirstName      string `json:"firstName" bson:"firstName"`
	LastName       string `json:"lastName" bson:"lastName"`
	Email          string `json:"email" bson:"email"`
	DialCode       string `json:"dialCode" bson:"dialCode"`
	CountryCode    string `json:"countryCode" bson:"countryCode"`
	Number         string `json:"number" bson:"number"`
	Qualifications string `json:"qualifications" bson:"qualifications"`
	Longitude      string `json:"longitude" bson:"longitude"`
	Latitude       string `json:"latitude" bson:"latitude"`
	Address        string `json:"address" bson:"address"`
}

type AddSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
