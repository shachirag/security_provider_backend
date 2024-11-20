package entourage

type AddBookingReqDto struct {
	UserID    string         `json:"userId"`
	GuardType string         `json:"guardType"`
	Purpose   string         `json:"purpose"`
	DateTime  string         `json:"dateTime"`
	Entourage Entourage      `json:"entourage"`
	Price     EntouragePrice `json:"price"`
}

type Entourage struct {
	IsMoreThanOneLocation bool                 `json:"isMoreThanOneLocation" bson:"isMoreThanOneLocation"`
	BusinesssInformation  BusinesssInformation `json:"businesssInformation" bson:"businesssInformation"`
	PolyLine              []PolyLine           `json:"polyLine" bson:"polyLine"`
	MoreLocations         []MoreLocations      `json:"moreLocations" bson:"moreLocations"`
}

type BusinesssInformation struct {
	Name string `json:"name"`
}

type MoreLocations struct {
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	Address       string  `json:"address"`
	StayTimeInHrs int64   `json:"stayTimeInHrs"`
}

type PolyLine struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type EntouragePrice struct {
	SubTotal    float64 `json:"subTotal"`
	MichTax     float64 `json:"michTax"`
	FedTax      float64 `json:"fedTax"`
	TotalTaxes  float64 `json:"totalTaxes"`
	TotalAmount float64 `json:"totalAmount"`
	Package     Package `json:"package"`
}

type Package struct {
	Name             string         `json:"name"`
	NoOfGuards       int64          `json:"noOfGuards"`
	AllotedTimeInHrs int64          `json:"allotedTimeInHrs"`
	PackageCharge    float64        `json:"packageCharge"`
	CompanyVehicle   CompanyVehicle `json:"companyVehicle"`
}

type CompanyVehicle struct {
	NeedCompanyVehicle bool    `json:"needCompanyVehicle"`
	VehicleName        *string `json:"vehicleName"`
	AddionalCharges    *string `json:"addionalCharges"`
}

type AddBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
