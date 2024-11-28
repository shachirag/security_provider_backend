package commonApis

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EntouragePackagesResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    []EntouragePackages `json:"data"`
}

type EntouragePackages struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	Name           string             `json:"name" bson:"name"`
	GuardsAllotted int64              `json:"guardsAllotted" bson:"guardsAllotted"`
	TimeAllotted   int64              `json:"timeAllotted" bson:"timeAllotted"`
	ArmedType      ArmedType          `json:"armedType" bson:"armedType"`
	UnarmedType    UnarmedType        `json:"unarmedType" bson:"unarmedType"`
}

type ArmedType struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}

type UnarmedType struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}
