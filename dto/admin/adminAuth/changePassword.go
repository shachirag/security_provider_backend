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
	CancelReason *string             `json:"cancelReason" bson:"cancelReason"`
	GuardId      *primitive.ObjectID `json:"guardId" bson:"guardId"`
	VehicleId    *primitive.ObjectID `json:"vehicleId" bson:"vehicleId"`
}

type StatusResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
