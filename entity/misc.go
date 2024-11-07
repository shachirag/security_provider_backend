package entity

type MiscEntity struct {
	Id              string          `json:"id" bson:"_id"`
	GuardInCustomer GuardInCustomer `json:"guardInCustomer" bson:"guardInCustomer"`
}

type GuardInCustomer struct {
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

type MiscTimerPricePerMinuteEntity struct {
	Id    string  `json:"id" bson:"_id"`
	Price float64 `json:"price" bson:"price"`
}

type BusinessesEntity struct {
	Id         string     `json:"id" bson:"_id"`
	Businesses []Business `json:"businesses" bson:"businesses"`
}

type Business struct {
	Name  string  `json:"name" bson:"name"`
	Price float64 `json:"price" bson:"price"`
}

type DressCodesEntity struct {
	Id         string       `json:"id" bson:"_id"`
	DressCodes []DressCodes `json:"dressCodes" bson:"dressCodes"`
}

type DressCodes struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type EntouragePackageMiscEntity struct {
	Id                string              `json:"id" bson:"_id"`
	EntouragePackages []EntouragePackages `json:"entouragePackages" bson:"entouragePackages"`
}

type EntouragePackages struct {
	Name                  string  `json:"name" bson:"name"`
	GuardsAssigned        string  `json:"guardsAssigned" bson:"guardsAssigned"`
	AllotedTimeInHrs      int64   `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
	OvertimeChargesPerHrs float64 `json:"overtimeChargesPerHrs" bson:"overtimeChargesPerHrs"`
	PackageCharge         float64 `json:"packageCharge" bson:"packageCharge"`
}
