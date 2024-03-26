package vehicle

type UpdateVehicleReqDto struct {
	Brand           string `json:"brand" bson:"brand"`
	CarNumber       string `json:"carNumber" bson:"carNumber"`
	InsuranceNumber string `json:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber        string `json:"rcNumber" bson:"rcNumber"`
	OldRcDoc        string `json:"oldRcDoc" bson:"oldRcDoc"`
	OldInsuranceDoc string `json:"oldInsuranceDoc" bson:"oldInsuranceDoc"`
	OldCarImage     string `json:"oldCarImage" bson:"oldCarImage"`
}

type UpdateVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
