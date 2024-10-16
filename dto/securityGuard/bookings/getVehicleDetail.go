package guardBookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetVehicleRes struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    VehicleResponse `json:"data"`
}

type VehicleResponse struct {
	Id                          primitive.ObjectID `json:"id" bson:"_id"`
	Car                         Car                `json:"car" bson:"car"`
	Insurance                   Insurance          `json:"insurance" bson:"insurance"`
	Rc                          Rc                 `json:"rc" bson:"rc"`
	Year                        string             `json:"year" bson:"year"`
	Make                        string             `json:"make" bson:"make"`
	Model                       string             `json:"model" bson:"model"`
	Number                      string             `json:"number" bson:"number"`
	VehicleIdentificationNumber string             `json:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string             `json:"licensePlate" bson:"licensePlate"`
}

type Car struct {
	Image                       string `json:"image" bson:"image"`
	Year                        string `json:"year" bson:"year"`
	Make                        string `json:"make" bson:"make"`
	Model                       string `json:"model" bson:"model"`
	AssetNumber                 string `json:"assetNumber" bson:"assetNumber"`
	VehicleIdentificationNumber string `json:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string `json:"licensePlate" bson:"licensePlate"`
}

type Insurance struct {
	PolicyNumber string `json:"policyNumber" bson:"policyNumber"`
	InsuranceDoc string `json:"insuranceDoc" bson:"insuranceDoc"`
}

type Rc struct {
	RcDoc string `json:"rcDoc" bson:"rcDoc"`
}
