package securityRideShare

type GetSecurityRideShareMiscResDto struct {
	Status  bool                    `json:"status"`
	Message string                  `json:"message"`
	Data    SecurityRideShareMisRes `json:"data"`
}

type SecurityRideShareMisRes struct {
	SecurityRideShareMisEntity SecurityRideSharePricesDetails `json:"securityRideShare" bson:"securityRideShare"`
}

type SecurityRideSharePricesDetails struct {
	Info           Info                     `json:"info" bson:"info"`
	Guards         []SecurityRideShareGuard `json:"guards" bson:"guards"`
	PricePerMile   float64                  `json:"pricePerMile" bson:"pricePerMile"`
	PricePerMinute float64                  `json:"pricePerMinute" bson:"pricePerMinute"`
	PatrolService  float64                  `json:"patrolService" bson:"patrolService"`
	Vehicles       []Vehicles               `json:"vehicles" bson:"vehicles"`
}

type HowMuchTimePrice struct {
	Hour  int64   `json:"hour" bson:"hour"`
	Price float64 `json:"price" bson:"price"`
}

type Vehicles struct {
	Name  string  `json:"name" bson:"name"`
	Price float64 `json:"price" bson:"price"`
}

type GuardInfoMisc struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type SecurityRideShareGuard struct {
	Info             GuardInfoMisc          `json:"info" bson:"info"`
	Fees             []SecurityRideShareFee `json:"fees" bson:"fees"`
	HowMuchTimePrice []HowMuchTimePrice     `json:"howMuchTimePrice" bson:"howMuchTimePrice"`
}

type SecurityRideShareFee struct {
	Price float64 `json:"price" bson:"price"`
}

type Info struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}
