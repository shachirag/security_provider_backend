package onsiteProtection

type AddBookingReqDto struct {
	UserID             string   `json:"userId"`
	GuardType          string   `json:"guardType"`
	GuardOverTimePrice float64  `json:"guardOverTimePrice" bson:"guardOverTimePrice"`
	Purpose            string   `json:"purpose"`
	Location           Location `json:"location"`
	Price              Price    `json:"price"`
}

type Site struct {
	SiteLat     float64 `json:"siteLat"`
	SiteLng     float64 `json:"siteLng"`
	SiteAddress string  `json:"siteAddress"`
}

type OtherLocations struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address"`
}

type WillGuardLeaveProperty struct {
	Status         bool              `json:"status"`
	OtherLocations *[]OtherLocations `json:"otherLocations"`
}

type PolyLine struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Location struct {
	DressCode                    DressCode              `json:"dressCode" bson:"dressCode"`
	NoOfGuards                   int64                  `json:"noOfGuards" bson:"noOfGuards"`
	VehicleType                  string                 `json:"vehicleType" bson:"vehicleType"`
	NoOfVehicles                 *int64                 `json:"noOfVehicles,omitempty" bson:"noOfVehicles,omitempty"`
	NoOfSUVs                     *int64                 `json:"noOfSUVs,omitempty" bson:"noOfSUVs,omitempty"`
	NoOfLuvs                     *int64                 `json:"noOfLuvs,omitempty" bson:"noOfLuvs,omitempty"`
	BusinessInformation          *BusinessInformation   `json:"businessInformation" bson:"businessInformation"`
	CustomerInformation          *CustomerInformation   `json:"customerInformation" bson:"customerInformation"`
	BookingNewType               string                 `json:"bookingNewType" bson:"bookingNewType"`
	IsGateCode                   *string                `json:"isGateCode" bson:"isGateCode"`
	Notes                        *string                `json:"notes,omitempty" bson:"notes,omitempty"`
	GuardsRoleAndResponsiblities string                 `json:"guardsRoleAndResponsiblities" bson:"guardsRoleAndResponsiblities"`
	NeededHours                  int64                  `json:"neededHours" bson:"neededHours"`
	IsMulitpleDays               IsMulitpleDays         `json:"isMulitpleDays" bson:"isMulitpleDays"`
	WillNeedPatrolServices       bool                   `json:"willNeedPatrolServices" bson:"willNeedPatrolServices"`
	Site                         Site                   `json:"site"`
	WillGuardLeaveProperty       WillGuardLeaveProperty `json:"willGuardLeaveProperty"`
	PolyLine                     []PolyLine             `json:"polyLine"`
	DistanceInKm                 float64                `json:"distanceInKm"`
	DurationInMint               float64                `json:"durationInMint"`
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

type BusinessInformation struct {
	Name               string             `json:"name" bson:"name"`
	Email              string             `json:"email" bson:"email"`
	Business           BusinessBookingReq `json:"business" bson:"business"`
	ContactInformation ContactInformation `json:"contactInformation" bson:"contactInformation"`
}

type ContactInformation struct {
	FirstName   string      `json:"firstName" bson:"firstName"`
	LastName    string      `json:"lastName" bson:"lastName"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
}

type BusinessBookingReq struct {
	Name string `json:"name" bson:"name"`
	// Price float64 `json:"price" bson:"price"`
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

type DurationPrice struct {
	DurationInHour int64   `json:"durationInHour"`
	Price          float64 `json:"price"`
}

type DistancePrice struct {
	DistanceInKm float64 `json:"distanceInKm"`
	Price        float64 `json:"price"`
}

type Price struct {
	DurationPrice      *DurationPrice `json:"durationPrice"`
	DistancePrice      *DistancePrice `json:"distancePrice"`
	PatrolServicePrice *float64       `json:"patrolServicePrice"`
	SubTotal           float64        `json:"subTotal"`
	MichTax            float64        `json:"michTax"`
	FedTax             float64        `json:"fedTax"`
	TotalTaxes         float64        `json:"totalTaxes"`
	TotalAmount        float64        `json:"totalAmount"`
}

type StatusResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type HowMuchTime struct {
	Hour  int64   `json:"hour" bson:"hour"`
	Price float64 `json:"price" bson:"price"`
}

type AddBookingResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type Route struct {
	Legs []Leg `json:"legs"`
}

type DirectionsResponse struct {
	Routes []Route `json:"routes"`
}

type Leg struct {
	Distance      Distance `json:"distance"`
	Duration      Duration `json:"duration"`
	StartLocation string   `json:"start_address"`
	// StartingLocation entity.StartingLocation `json:"startingLocation"`
	Steps []Step `json:"steps"`
}

type Distance struct {
	Text  string `json:"text"`
	Value int    `json:"value"`
}

type Duration struct {
	Text  string `json:"text"`
	Value int    `json:"value"`
}

type Step struct {
	Distance      Distance     `json:"distance"`
	Duration      Duration     `json:"duration"`
	EndLocation   LocationData `json:"end_location"`
	StartLocation LocationData `json:"start_location"`
	Instructions  string       `json:"html_instructions"`
	Maneuver      string       `json:"maneuver"`
	TravelMode    string       `json:"travel_mode"`
	Polyline      struct {
		Points string `json:"points"`
	} `json:"polyline"`
}

type LocationData struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Polyline struct {
	Points string `json:"points"`
}
