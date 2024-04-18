package bookings

type GetCompletedBookingsPaginationRes struct {
	Status  bool                                `json:"status"`
	Message string                              `json:"message"`
	Data    CompletedBookingsPaginationResponse `json:"data"`
}

type CompletedBookingsPaginationResponse struct {
	Total       int             `json:"total"`
	PerPage     int             `json:"perPage"`
	CurrentPage int             `json:"currentPage"`
	TotalPages  int             `json:"totalPages"`
	BookingsRes []GetBookingRes `json:"bookings"`
}
