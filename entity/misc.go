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
	Name          string  `json:"name" bson:"name"`
	Price         float64 `json:"price" bson:"price"`
	SecurityLevel string  `json:"securityLevel" bson:"securityLevel"`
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

type SecurityRideShareMiscEntity struct {
	Id                         string                         `json:"id" bson:"_id"`
	SecurityRideShareMisEntity SecurityRideSharePricesDetails `json:"securityRideShare" bson:"securityRideShare"`
}

type SecurityRideSharePricesDetails struct {
	Info           Info                     `json:"info" bson:"info"`
	Guards         []SecurityRideShareGuard `json:"guards" bson:"guards"`
	Vehicles       []VehiclesMisc           `json:"vehicles" bson:"vehicles"`
	PricePerMile   float64                  `json:"pricePerMile" bson:"pricePerMile"`
	PricePerMinute float64                  `json:"pricePerMinute" bson:"pricePerMinute"`
	PatrolService  float64                  `json:"patrolService" bson:"patrolService"`
}

type HowMuchTimePrice struct {
	Hour  int64   `json:"hour" bson:"hour"`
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

type OnsiteProtectionMiscEntity struct {
	OnsiteProtection OnsiteProtectionPricesDetails `json:"onsiteProtection" bson:"onsiteProtection"`
}

type OnsiteProtectionPricesDetails struct {
	Info          Info                    `json:"info" bson:"info"`
	Guards        []OnsiteProtectionGuard `json:"guards" bson:"guards"`
	PricePerMile  float64                 `json:"pricePerMile" bson:"pricePerMile"`
	PatrolService float64                 `json:"patrolService" bson:"patrolService"`
	Vehicles      []VehiclesMisc          `json:"vehicles" bson:"vehicles"`
}

type VehiclesMisc struct {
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
	Hourly float64 `json:"overTimeHourly" bson:"overTimeHourly"`
}

type EntourageMiscEntity struct {
	EntouragePricesDetails EntouragePricesDetails `json:"entouragePackage" bson:"entouragePackage"`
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
