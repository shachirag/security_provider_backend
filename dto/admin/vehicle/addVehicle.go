package vehicle

type AddVehicleReqDto struct {
	Brand           string `json:"brand" bson:"brand"`
	CarNumber       string `json:"carNumber" bson:"carNumber"`
	InsuranceNumber string `json:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber        string `json:"rcNumber" bson:"rcNumber"`
}

type AddVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
