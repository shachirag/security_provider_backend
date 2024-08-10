package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerEntity struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	CustomerId        string             `json:"customerId" bson:"customerId"`
	Name              string             `json:"name" bson:"name"`
	Email             string             `json:"email" bson:"email"`
	Image             string             `json:"image" bson:"image"`
	PhoneNumber       PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Password          string             `json:"password" bson:"password"`
	IsDeleted         bool               `json:"isDeleted" bson:"isDeleted"`
	Reviews           Reviews            `json:"reviews" bson:"reviews"`
	AppleId           string             `json:"appleId" bson:"appleId"`
	GoogleId          string             `json:"googleId" bson:"googleId"`
	TotalUnreadCounts int64              `json:"totalUnreadCounts" bson:"totalUnreadCounts"`
	DefaultCard       *DefaultCard       `json:"defaultCard,omitempty" bson:"defaultCard,omitempty"`
	DeviceInfo        DeviceInfo         `json:"deviceInfo" bson:"deviceInfo"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
	GetStreamInfo     GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`
}

type GetStreamInfo struct {
	StreamToken string `json:"streamToken" bson:"streamToken"`
	StreamId    string `json:"streamId" bson:"streamId"`
}

type DeviceInfo struct {
	Token string `json:"token" bson:"token"`
	Type  string `json:"type" bson:"type"`
}

type DefaultCard struct {
	Id          string `json:"id"`
	ExpiryMonth int32  `json:"expiryMonth"`
	ExpiryYear  int32  `json:"expiryYear"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}
