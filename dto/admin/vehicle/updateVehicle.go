package vehicle

type UpdateVehicleReqDto struct {
	PolicyNumber                string `json:"policyNumber" form:"policyNumber" bson:"policyNumber"`
	OldRcDoc                    string `json:"oldRcDoc" form:"oldRcDoc" bson:"oldRcDoc"`
	OldInsuranceDoc             string `json:"oldInsuranceDoc" form:"oldInsuranceDoc" bson:"oldInsuranceDoc"`
	OldCarImage                 string `json:"oldCarImage" form:"oldCarImage" bson:"oldCarImage"`
	Year                        string `json:"year" bson:"year"`
	Make                        string `json:"make" bson:"make"`
	Model                       string `json:"model" bson:"model"`
	AssetNumber                 string `json:"assetNumber" bson:"assetNumber"`
	VehicleIdentificationNumber string `json:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string `json:"licensePlate" bson:"licensePlate"`
}

type UpdateVehicleResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
