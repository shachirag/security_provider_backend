package dashboard

type GetAllCounts struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    DashboardCount `json:"data"`
}

type DashboardCount struct {
	VehiclesCount     int64 `json:"vehiclesCount"`
	GuardsCount       int64 `json:"guardsCount"`
	BookingRequests   int64 `json:"bookingRequests"`
	OngoingBookings   int64 `json:"ongoingBookings"`
	UpcomingBookings  int64 `json:"UpcomingBookings"`
	BookingsCompleted int64 `json:"bookingsCompleted"`
}
