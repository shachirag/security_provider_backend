package commonApis

type CheckBookinStatusRes struct {
	Status        bool   `json:"status"`
	Message       string `json:"message"`
	BookingStatus string `json:"bookingStatus"`
}
