package commonApis

type CheckBookinStatusRes struct {
	Status           bool   `json:"status"`
	Message          string `json:"message"`
	IsOngoingBooking bool   `json:"isOngoingBooking"`
	OngoingStatus    string `json:"ongoingStatus"`
}
