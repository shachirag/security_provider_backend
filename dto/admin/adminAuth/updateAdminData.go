package adminAuth

import "time"

type UpdateAdminReqDto struct {
	FirstName string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName  string `json:"lastName" form:"lastName" bson:"lastName"`
	Image     string `json:"image" form:"image" bson:"image"`
}

type UpdateAdminResDto struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    UpdatedData `json:"data"`
}

type UpdatedData struct {
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Email  string    `json:"email"`
	Image     string    `json:"image"`
	UpdatedAt time.Time `json:"updatedAt"`
}
