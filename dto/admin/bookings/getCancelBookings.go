package bookings

type GetCancelledBookingsPaginationRes struct {
	Status  bool                                `json:"status"`
	Message string                              `json:"message"`
	Data    CancelledBookingsPaginationResponse `json:"data"`
}

type CancelledBookingsPaginationResponse struct {
	Total       int             `json:"total"`
	PerPage     int             `json:"perPage"`
	CurrentPage int             `json:"currentPage"`
	TotalPages  int             `json:"totalPages"`
	BookingsRes []GetBookingRes `json:"bookings"`
}
