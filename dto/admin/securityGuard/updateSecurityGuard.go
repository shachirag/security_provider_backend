package securityGuard

type UpdateSecurityGuardReqDto struct {
	FirstName             string   `json:"firstName" bson:"firstName"`
	LastName              string   `json:"lastName" bson:"lastName"`
	Email                 string   `json:"email" bson:"email"`
	DialCode              string   `json:"dialCode" bson:"dialCode"`
	CountryCode           string   `json:"countryCode" bson:"countryCode"`
	Number                string   `json:"number" bson:"number"`
	Longitude             string   `json:"longitude" bson:"longitude"`
	Latitude              string   `json:"latitude" bson:"latitude"`
	Address               string   `json:"address" bson:"address"`
	OldQualifications     []string `json:"oldQualifications" bson:"oldQualifications"`
	OldIdProofs           []string `json:"oldIdProofs" bson:"oldIdProofs"`
	OldSecurityGuardImage string   `json:"oldSecurityGuardImage" bson:"oldSecurityGuardImage"`
}

type UpdateSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
