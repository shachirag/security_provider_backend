package commonApis

type EntouragePackagesResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    []EntouragePackages `json:"data"`
}

type EntouragePackages struct {
	Name                  string  `json:"name" bson:"name"`
	GuardsAssigned        string  `json:"guardsAssigned" bson:"guardsAssigned"`
	AllotedTimeInHrs      int64   `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
	OvertimeChargesPerHrs float64 `json:"overtimeChargesPerHrs" bson:"overtimeChargesPerHrs"`
	PackageCharge         float64 `json:"packageCharge" bson:"packageCharge"`
}
