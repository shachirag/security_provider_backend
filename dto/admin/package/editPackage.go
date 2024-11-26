package packageDto

type EditPackageReqDto struct {
	Name           string             `json:"name" bson:"name"`
	GuardsAllotted int64              `json:"guardsAllotted" bson:"guardsAllotted"`
	TimeAllotted   int64              `json:"timeAllotted" bson:"timeAllotted"`
	IsDeleted      bool               `json:"isDeleted" bson:"isDeleted"`
	ArmedType      EditArmedTypeReq   `json:"armedType" bson:"armedType"`
	UnarmedType    EditUnarmedTypeReq `json:"unarmedType" bson:"unarmedType"`
}

type EditArmedTypeReq struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}

type EditUnarmedTypeReq struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}

type EditPackageResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
