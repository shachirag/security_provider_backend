package adminAuth

import "go.mongodb.org/mongo-driver/bson/primitive"

type ChangeAdminPasswordReqDto struct {
	CurrentPassword string `json:"currentPassword" bson:"currentPassword"`
	NewPassword     string `json:"newPassword" bson:"newPassword"`
	ConfirmPassword string `json:"confirmPassword" bson:"confirmPassword"`
}

type ChangeAdminPasswordResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type BookingStatusReqDto struct {
	CancelReason *string     `json:"cancelReason" bson:"cancelReason"`
	Guards       *[]Guards   `json:"guards" bson:"guards"`
	Vehicles     *[]Vehicles `json:"vehicles" bson:"vehicles"`
}

type DeleteMultipleBookingsReqDto struct {
	BookingIds   []string `json:"bookingIds" bson:"bookingIds"`
	DeleteReason string   `json:"deleteReason" bson:"deleteReason"`
}

type DeleteMultipleBookingsResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type Guards struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type Vehicles struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type StatusResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
