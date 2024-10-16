package vehicle

type AddVehicleReqDto struct {
	AssetNumber                 string `json:"assetNumber" form:"assetNumber" bson:"assetNumber"`
	Year                        string `json:"year" form:"year" bson:"year"`
	Make                        string `json:"make" form:"make" bson:"make"`
	Model                       string `json:"model" form:"model" bson:"model"`
	PolicyNumber                string `json:"policyNumber" form:"policyNumber" bson:"policyNumber"`
	VehicleIdentificationNumber string `json:"vehicleIdentificationNumber" form:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string `json:"licensePlate" form:"licensePlate" bson:"licensePlate"`
}

type AddVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type DeleteVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
