package securityGuard

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddSecurityGuardReqDto struct {
	FirstName   string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName    string `json:"lastName" form:"lastName" bson:"lastName"`
	Email       string `json:"email" form:"email" bson:"email"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" form:"countryCode" bson:"countryCode"`
	Number      string `json:"number" form:"number" bson:"number"`
	// Longitude         string   `json:"longitude" form:"longitude" bson:"longitude"`
	// Latitude          string   `json:"latitude" form:"latitude" bson:"latitude"`
	Address           string   `json:"address" form:"address" bson:"address"`
	QualificationName []string `json:"qualificationName" form:"qualificationName" bson:"qualificationName"`
}

type DeleteMultipleGuardsReqDto struct {
	GuardIds     []primitive.ObjectID `json:"guardIds" bson:"guardIds"`
	DeleteReason string               `json:"deleteReason" bson:"deleteReason"`
}

type DeleteMultipleGuardsResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type AddSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
