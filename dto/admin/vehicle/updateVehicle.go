package vehicle

type UpdateVehicleReqDto struct {
	Brand           string `json:"brand" form:"brand" bson:"brand"`
	CarNumber       string `json:"carNumber" form:"carNumber" bson:"carNumber"`
	InsuranceNumber string `json:"insuranceNumber" form:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber        string `json:"rcNumber" form:"rcNumber" bson:"rcNumber"`
	OldRcDoc        string `json:"oldRcDoc" form:"oldRcDoc" bson:"oldRcDoc"`
	OldInsuranceDoc string `json:"oldInsuranceDoc" form:"oldInsuranceDoc" bson:"oldInsuranceDoc"`
	OldCarImage     string `json:"oldCarImage" form:"oldCarImage" bson:"oldCarImage"`
}

type UpdateVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
