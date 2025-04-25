package entourage

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddBookingReqDto struct {
	UserID             string         `json:"userId"`
	GuardType          string         `json:"guardType"`
	GuardOverTimePrice float64        `json:"guardOverTimePrice"`
	Purpose            string         `json:"purpose"`
	DateTime           string         `json:"dateTime"`
	Entourage          Entourage      `json:"entourage"`
	Price              EntouragePrice `json:"price"`
}

type Entourage struct {
	DressCode             DressCode             `json:"dressCode" bson:"dressCode"`
	IsMoreThanOneLocation bool                  `json:"isMoreThanOneLocation" bson:"isMoreThanOneLocation"`
	BookingNewType        string                `json:"bookingNewType" bson:"bookingNewType"`
	IsGateCode            *string               `json:"isGateCode,omitempty" bson:"isGateCode,omitempty"`
	Notes                 *string               `json:"notes,omitempty" bson:"notes,omitempty"`
	BusinesssInformation  *BusinesssInformation `json:"businessInformation,omitempty" bson:"businessInformation,omitempty"`
	CustomerInformation   *CustomerInformation  `json:"customerInformation,omitempty" bson:"customerInformation,omitempty"`
	PolyLine              []PolyLine            `json:"polyLine" bson:"polyLine"`
	MoreLocations         []MoreLocations       `json:"moreLocations" bson:"moreLocations"`
	IsMulitpleDays        *IsMulitpleDays       `json:"isMulitpleDays" bson:"isMulitpleDays"`
}

type IsMulitpleDays struct {
	Status                bool    `json:"status" bson:"status"`
	DateTime              *string `json:"dateTime"  bson:"dateTime"`
	ArrivalTime           *string `json:"arrivalTime"  bson:"arrivalTime"`
	ArrivalTimeForEachDay *string `json:"arrivalTimeForEachDay"  bson:"arrivalTimeForEachDay"`
	EndTimeForEachDay     *string `json:"endTimeForEachDay"  bson:"endTimeForEachDay"`
	FromDate              *string `json:"fromDate,omitempty" bson:"fromDate,omitempty"`
	ToDate                *string `json:"toDate,omitempty" bson:"toDate,omitempty"`
}

type CustomerInformation struct {
	FirstName            string      `json:"firstName" bson:"firstName"`
	LastName             string      `json:"lastName" bson:"lastName"`
	Email                string      `json:"email" bson:"email"`
	StreetAddress        string      `json:"streetAddress" bson:"streetAddress"`
	PhoneNumber          PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	SecondaryPhoneNumber PhoneNumber `json:"secondaryPhoneNumber" bson:"secondaryPhoneNumber"`
}

type DressCode struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type BusinesssInformation struct {
	Name               string                `json:"name" bson:"name"`
	Email              string                `json:"email" bson:"email"`
	Business           BusinessBookingEntity `json:"business" bson:"business"`
	ContactInformation ContactInformation    `json:"contactInformation" bson:"contactInformation"`
}

type ContactInformation struct {
	FirstName   string      `json:"firstName" bson:"firstName"`
	LastName    string      `json:"lastName" bson:"lastName"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
}

type BusinessBookingEntity struct {
	Name string `json:"name" bson:"name"`
	// Price float64 `json:"price" bson:"price"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}

type MoreLocations struct {
	Lat               float64 `json:"lat"`
	Lng               float64 `json:"lng"`
	Address           string  `json:"address"`
	StayTimeInMinutes int64   `json:"stayTimeInMinutes"`
}

type PolyLine struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type EntouragePrice struct {
	SubTotal    float64     `json:"subTotal"`
	MichTax     float64     `json:"michTax"`
	FedTax      float64     `json:"fedTax"`
	TotalTaxes  float64     `json:"totalTaxes"`
	TotalAmount float64     `json:"totalAmount"`
	Package     *Package    `json:"package"`
	NonPackage  *NonPackage `json:"nonPackage"`
}

type NonPackage struct {
	NoOfGuards       int64   `json:"noOfGuards" bson:"noOfGuards"`
	VehicleType      string  `json:"vehicleType" bson:"vehicleType"`
	NoOfVehicles     *int64  `json:"noOfVehicles" bson:"noOfVehicles"`
	NoOfSUVs         *int64  `json:"noOfSUVs" bson:"noOfSUVs"`
	NoOfLuvs         *int64  `json:"noOfLuvs" bson:"noOfLuvs"`
	AllotedTimeInHrs float64 `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
}

type Package struct {
	Id               primitive.ObjectID `json:"id"`
	Name             string             `json:"name"`
	NoOfGuards       int64              `json:"noOfGuards"`
	AllotedTimeInHrs int64              `json:"allotedTimeInHrs"`
	PackageCharge    float64            `json:"packageCharge"`
	CompanyVehicle   CompanyVehicle     `json:"companyVehicle"`
}

type CompanyVehicle struct {
	NeedCompanyVehicle bool     `json:"needCompanyVehicle"`
	VehicleName        *string  `json:"vehicleName"`
	AddionalCharges    *float64 `json:"addionalCharges"`
}

type AddBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
