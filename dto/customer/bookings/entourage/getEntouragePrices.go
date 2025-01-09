package entourage

type GetEntourageMiscResDto struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    EntourageMisRes `json:"data"`
}

type EntourageMisRes struct {
	EntouragePricesDetails EntouragePricesDetails `json:"entouragePackage" bson:"entouragePackage"`
}

type EntouragePricesDetails struct {
	Info          Info             `json:"info" bson:"info"`
	Guards        []EntourageGuard `json:"guards" bson:"guards"`
	PricePerMile  float64          `json:"pricePerMile" bson:"pricePerMile"`
	PatrolService float64          `json:"patrolService" bson:"patrolService"`
	Vehicles      []Vehicles       `json:"vehicles" bson:"vehicles"`
}

type Vehicles struct {
	Name  string  `json:"name" bson:"name"`
	Price float64 `json:"price" bson:"price"`
}

type EntourageGuard struct {
	Info           Info             `json:"info" bson:"info"`
	SecurityLevels []SecurityLevels `json:"securityLevels" bson:"securityLevels"`
}

type Info struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type SecurityLevels struct {
	Name       string  `json:"name" bson:"name"`
	Price      float64 `json:"price" bson:"price"`
	Hourly     float64 `json:"overTimeHourly" bson:"overTimeHourly"`
	TimeHourly float64 `json:"timeHourly" bson:"timeHourly"`
}
