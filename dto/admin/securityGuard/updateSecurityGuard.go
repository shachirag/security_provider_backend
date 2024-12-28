package securityGuard

type UpdateSecurityGuardReqDto struct {
	FirstName string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName  string `json:"lastName" form:"lastName" bson:"lastName"`
	// Email       string `json:"email" form:"email" bson:"email"`
	Number string `json:"number" form:"number" bson:"number"`
	// Longitude             string   `json:"longitude" bson:"longitude"`
	// Latitude              string   `json:"latitude" bson:"latitude"`
	Address               string   `json:"address" form:"address" bson:"address"`
	QualificationName     []string `json:"qualificationName" form:"qualificationName" bson:"qualificationName"`
	OldIdProofs           []string `json:"oldIdProofs" form:"oldIdProofs" bson:"oldIdProofs"`
	OldSecurityGuardImage string   `json:"oldSecurityGuardImage" form:"oldSecurityGuardImage" bson:"oldSecurityGuardImage"`
}

type UpdateSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteSecurityGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
