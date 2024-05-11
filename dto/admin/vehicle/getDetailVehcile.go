package vehicle

import (
	"time"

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
	IsDeleted                   bool               `json:"isDeleted" bson:"isDeleted"`
	CreatedAt                   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt                   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type Car struct {
	Brand                       string `json:"brand" bson:"brand"`
	CarNumber                   string `json:"carNumber" bson:"carNumber"`
	Image                       string `json:"image" bson:"image"`
	Year                        string `json:"year" bson:"year"`
	Make                        string `json:"make" bson:"make"`
	Model                       string `json:"model" bson:"model"`
	Number                      string `json:"number" bson:"number"`
	VehicleIdentificationNumber string `json:"vehicleIdentificationNumber" bson:"vehicleIdentificationNumber"`
	LicensePlate                string `json:"licensePlate" bson:"licensePlate"`
}

type Insurance struct {
	InsuranceNumber string `json:"insuranceNumber" bson:"insuranceNumber"`
	InsuranceDoc    string `json:"insuranceDoc" bson:"insuranceDoc"`
}

type Rc struct {
	RcNumber string `json:"rcNumber" bson:"rcNumber"`
	RcDoc    string `json:"rcDoc" bson:"rcDoc"`
}
