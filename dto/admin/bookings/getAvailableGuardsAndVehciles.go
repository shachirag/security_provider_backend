package bookings

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetAvailableGuardsVehiclesResDto struct {
	Status  bool                       `json:"status"`
	Message string                     `json:"message"`
	Data    AvailableGuardsVehiclesRes `json:"data"`
}

type AvailableGuardsVehiclesRes struct {
	AvailableGuards   []AvailableGuards   `json:"availableGuards"`
	AvailableVehicles []AvailableVehicles `json:"availableVehicles"`
}

type AvailableGuards struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Image     string             `json:"image" bson:"image"`
	AvgRating string             `json:"avgRating" bson:"avgRating"`
}

type AvailableVehicles struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	CarName   string             `json:"carName" bson:"carName"`
	CarNumber string             `json:"carNumber" bson:"carNumber"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Image     string             `json:"image" bson:"image"`
}
