package guardBookings

type BokkingStatusResDto struct {
	Status        bool   `json:"status"`
	Message       string `json:"message"`
	OngoingStatus string `json:"ongoingStatus"`
}
