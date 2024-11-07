package guardBookings

type EntourageBookingResData struct {
	Status  bool                         `json:"status"`
	Message string                       `json:"message"`
	Data    []GetSecurityGuardBookingRes `json:"data"`
}
