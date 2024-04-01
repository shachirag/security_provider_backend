package onsiteProtection

type AddBookingReqDto struct {
	GuardType              string      `json:"guardType"`
	DateTime               string      `json:"dateTime"`
	Type                   string      `json:"type"`
	Purpose                string      `json:"purpose"`
	TotalAmount            float64     `json:"totalAmount"`
	GuardId                string      `json:"guardId"`
	CustomerId             string      `json:"customerId"`
	HowMuchTime            HowMuchTime `json:"howMuchTime"`
	PickupAddress          []string    `json:"pickupAddress"`
	Longitude              []string    `json:"longitude"`
	Latitude               []string    `json:"latitude"`
	WillGuardLeaveProperty bool        `json:"willGuardLeaveProperty"`
	Polylines              []Polylines `json:"polylines"`
}

type Polylines struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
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
