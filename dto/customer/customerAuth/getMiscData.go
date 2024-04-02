package customerAuth

type GetMiscResDto struct {
	Status  bool    `json:"status"`
	Message string  `json:"message"`
	Data    MiscRes `json:"data"`
}

type MiscRes struct {
	GuardsInCustomer GuardsInCustomer `json:"guardsInCustomer" bson:"guardsInCustomer"`
}

type GuardsInCustomer struct {
	OnsiteProtection  OnsiteProtection  `json:"onsiteProtection" bson:"onsiteProtection"`
	SecurityRideShare SecurityRideShare `json:"securityRideShare" bson:"securityRideShare"`
}

type OnsiteProtection struct {
	GuardInfo Info        `json:"info" bson:"info"`
	Guards    []GuardInfo `json:"guards" bson:"guards"`
}

type GuardInfo struct {
	Info       Info    `json:"info" bson:"info"`
	Fees       []Fee   `json:"fees" bson:"fees"`
	PricePerKm float64 `json:"pricePerKm" bson:"pricePerKm"`
}

type Info struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type Fee struct {
	Hour  int64   `json:"hour" bson:"hour"`
	Price float64 `json:"price" bson:"price"`
}

type SecurityRideShare struct {
	Info   Info        `json:"info" bson:"info"`
	Guards []GuardInfo `json:"guards" bson:"guards"`
}
