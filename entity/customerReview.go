package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerReviewEntity struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	CustomerId  primitive.ObjectID `json:"customerId" bson:"customerId"`
	GuardId     primitive.ObjectID `json:"guardId" bson:"guardId"`
	BookingId   primitive.ObjectID `json:"bookingId" bson:"bookingId"`
	Description string             `json:"description" bson:"description"`
	Rating      float64            `json:"rating" bson:"rating"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}
