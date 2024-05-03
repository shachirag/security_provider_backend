package vehicle

type AddVehicleReqDto struct {
	Brand           string `json:"brand" form:"brand" bson:"brand"`
	CarNumber       string `json:"carNumber" form:"carNumber" bson:"carNumber"`
	InsuranceNumber string `json:"insuranceNumber" form:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber        string `json:"rcNumber" form:"rcNumber" bson:"rcNumber"`
}

type AddVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
