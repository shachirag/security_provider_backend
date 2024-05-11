package vehicle

type AddVehicleReqDto struct {
	Brand                       string `json:"brand" form:"brand" bson:"brand"`
	CarNumber                   string `json:"carNumber" form:"carNumber" bson:"carNumber"`
	InsuranceNumber             string `json:"insuranceNumber" form:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber                    string `json:"rcNumber" form:"rcNumber" bson:"rcNumber"`
	Year                        string `json:"year" bson:"year"`
	Make                        string `json:"make" bson:"make"`
	Model                       string `json:"model" bson:"model"`
	Number                      string `json:"number" bson:"number"`
	VehicleIdentificationNumber string `json:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string `json:"licensePlate" bson:"licensePlate"`
}

type AddVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
