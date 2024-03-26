package vehicle

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetVehcilePaginationRes struct {
	Status  bool                      `json:"status"`
	Message string                    `json:"message"`
	Data    VehcilePaginationResponse `json:"data"`
}

type VehcilePaginationResponse struct {
	Total       int          `json:"total"`
	PerPage     int          `json:"perPage"`
	CurrentPage int          `json:"currentPage"`
	TotalPages  int          `json:"totalPages"`
	VehcileRes  []VehcileRes `json:"vehcileRes"`
}

type VehcileRes struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	CarNumber         string             `json:"carNumber" bson:"carNumber"`
	InsuranceNumber   string             `json:"insuranceNumber" bson:"insuranceNumber"`
	RcNumber          string             `json:"rcNumber" bson:"rcNumber"`
	Image             string             `json:"image" bson:"image"`
	BookingsCompleted int64              `json:"bookingsCompleted" bson:"bookingsCompleted"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}
