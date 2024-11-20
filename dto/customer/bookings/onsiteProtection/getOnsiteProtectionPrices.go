package onsiteProtection

type GetOnsiteProtectionMiscResDto struct {
	Status  bool                   `json:"status"`
	Message string                 `json:"message"`
	Data    OnsiteProtectionMisRes `json:"data"`
}

type OnsiteProtectionMisRes struct {
	OnsiteProtection       OnsiteProtectionPricesDetails `json:"onsiteProtection" bson:"onsiteProtection"`
	EntouragePricesDetails EntouragePricesDetails        `json:"entouragePackage" bson:"entouragePackage"`
}

type EntouragePricesDetails struct {
	Info          Info             `json:"info" bson:"info"`
	Guards        []EntourageGuard `json:"guards" bson:"guards"`
	PricePerMile  float64          `json:"pricePerMile" bson:"pricePerMile"`
	PatrolService float64          `json:"patrolService" bson:"patrolService"`
	Vehicles      []VehiclesMisc   `json:"vehicles" bson:"vehicles"`
}

type EntourageGuard struct {
	Info           Info             `json:"info" bson:"info"`
	SecurityLevels []SecurityLevels `json:"securityLevels" bson:"securityLevels"`
}

type OnsiteProtectionPricesDetails struct {
	Info          Info                    `json:"info" bson:"info"`
	Guards        []OnsiteProtectionGuard `json:"guards" bson:"guards"`
	PricePerMile  float64                 `json:"pricePerMile" bson:"pricePerMile"`
	PatrolService float64                 `json:"patrolService" bson:"patrolService"`
	Vehicles      []Vehicles              `json:"vehicles" bson:"vehicles"`
}

type VehiclesMisc struct {
	Name  string  `json:"name" bson:"name"`
	Price float64 `json:"price" bson:"price"`
}

type Vehicles struct {
	Name  string  `json:"name" bson:"name"`
	Price float64 `json:"price" bson:"price"`
}

type OnsiteProtectionGuard struct {
	Info           Info             `json:"info" bson:"info"`
	SecurityLevels []SecurityLevels `json:"securityLevels" bson:"securityLevels"`
}

type SecurityLevels struct {
	Name   string  `json:"name" bson:"name"`
	Price  float64 `json:"price" bson:"price"`
	Hourly float64 `json:"hourly" bson:"hourly"`
}

type Info struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}
