package securityGuard

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetSecurityGuardPaginationRes struct {
	Status  bool                            `json:"status"`
	Message string                          `json:"message"`
	Data    SecurityGuardPaginationResponse `json:"data"`
}

type SecurityGuardPaginationResponse struct {
	Total            int                `json:"total"`
	PerPage          int                `json:"perPage"`
	CurrentPage      int                `json:"currentPage"`
	TotalPages       int                `json:"totalPages"`
	SecurityGuardRes []SecurityGuardRes `json:"securityGuardRes"`
}

type SecurityGuardRes struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	FirstName         string             `json:"firstName" bson:"firstName"`
	LastName          string             `json:"lastName" bson:"lastName"`
	Email             string             `json:"email" bson:"email"`
	Image             string             `json:"image" bson:"image"`
	PhoneNumber       PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	BookingsCompleted int64              `json:"bookingsCompleted" bson:"bookingsCompleted"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}
