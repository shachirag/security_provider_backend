package securityRideShare

type AddBookingReqDto struct {
	UserID             string    `json:"userId"`
	GuardType          string    `json:"guardType"`
	GuardOverTimePrice float64   `json:"guardOverTimePrice" bson:"guardOverTimePrice"`
	Purpose            string    `json:"purpose"`
	DateTime           string    `json:"dateTime"`
	SubType            string    `json:"subType"`
	Price              Price     `json:"price"`
	Locations          Locations `json:"locations"`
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
	DurationPrice *DurationPrice `json:"durationPrice"`
	DistancePrice *DistancePrice `json:"distancePrice"`
	SubTotal      float64        `json:"subTotal"`
	MichTax       float64        `json:"michTax"`
	FedTax        float64        `json:"fedTax"`
	TotalTaxes    float64        `json:"totalTaxes"`
	TotalAmount   float64        `json:"totalAmount"`
}
type PickUp struct {
	PickupLat     string `json:"pickupLat"`
	PickupLng     string `json:"pickupLng"`
	PickupAddress string `json:"pickupAddress"`
}
type Drop struct {
	DropLat     string `json:"dropLat"`
	DropLng     string `json:"dropLng"`
	DropAddress string `json:"dropAddress"`
}
type PolyLine struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}
type Locations struct {
	VehiclesType   string     `json:"vehiclesType" bson:"vehiclesType"`
	DressCode      DressCode  `json:"dressCode" bson:"dressCode"`
	PickUp         PickUp     `json:"pickUp"`
	Drop           Drop       `json:"drop"`
	DistanceInKm   float64    `json:"distanceInKm"`
	DurationInMint int64      `json:"durationInMint"`
	PolyLine       []PolyLine `json:"polyLine"`
}

type DressCode struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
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
