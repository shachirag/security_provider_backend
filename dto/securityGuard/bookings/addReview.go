package guardBookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	ReviewsReqDto struct {
		CustomerId  primitive.ObjectID `json:"guardId" bson:"guardId"`
		Description string             `json:"description" bson:"description"`
		Rating      float64            `json:"rating" bson:"rating"`
		ServiceId   primitive.ObjectID `json:"serviceId" bson:"serviceId"`
	}
	ReviewsResDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)
