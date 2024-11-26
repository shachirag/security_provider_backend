package packageDto

type AddPackageReqDto struct {
	Name           string         `json:"name" bson:"name"`
	GuardsAllotted int64          `json:"guardsAllotted" bson:"guardsAllotted"`
	TimeAllotted   int64          `json:"timeAllotted" bson:"timeAllotted"`
	IsDeleted      bool           `json:"isDeleted" bson:"isDeleted"`
	ArmedType      ArmedTypeReq   `json:"armedType" bson:"armedType"`
	UnarmedType    UnarmedTypeReq `json:"unarmedType" bson:"unarmedType"`
}

type ArmedTypeReq struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}

type UnarmedTypeReq struct {
	SubType  string  `json:"subType" bson:"subType"`
	OverTime float64 `json:"overTime" bson:"overTime"`
	Price    float64 `json:"price" bson:"price"`
}

type AddPackageResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
