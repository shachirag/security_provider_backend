package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AdminEntity struct {
	Id                        primitive.ObjectID `json:"id" bson:"_id"`
	FirstName                 string             `json:"firstName" bson:"firstName"`
	LastName                  string             `json:"lastName" bson:"lastName"`
	Email                     string             `json:"email" bson:"email"`
	Image                     string             `json:"image" bson:"image"`
	IsDeleted                 bool               `json:"isDeleted" bson:"isDeleted"`
	Password                  string             `json:"password" bson:"password"`
	PhoneNumber               PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	TotalUnreadCounts         int64              `json:"totalUnreadCounts" bson:"totalUnreadCounts"`
	TotalLocationUnreadCounts int64              `json:"totalLocationUnreadCounts" bson:"totalLocationUnreadCounts"`
	CreatedAt                 time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt                 time.Time          `json:"updatedAt" bson:"updatedAt"`
	GetStreamInfo             GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`
}
