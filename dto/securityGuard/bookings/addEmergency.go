package guardBookings

type AddEmergencyReqDto struct {
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Address       string  `json:"address"`
	Status        string  `json:"status"`
	EmergencyName string  `json:"emergencyName"`
}

type AddEmergencyResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
