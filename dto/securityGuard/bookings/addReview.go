package guardBookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	ReviewsReqDto struct {
		CustomerId  primitive.ObjectID `json:"customerId" bson:"customerId"`
		Description string             `json:"description" bson:"description"`
		Rating      float64            `json:"rating" bson:"rating"`
		GuardId     primitive.ObjectID `json:"guardId" bson:"guardId"`
		BookingId   primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	}
	ReviewsResDto struct {
		Status  bool       `json:"status"`
		Message string     `json:"message"`
		Data    ReviewsRes `json:"data"`
	}
	ReviewsRes struct {
		Id          primitive.ObjectID `json:"id" bson:"id"`
		Description string             `json:"description" bson:"description"`
		Rating      float64            `json:"rating" bson:"rating"`
	}
)

type GenrateOtpResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Otp     string `json:"otp"`
}
