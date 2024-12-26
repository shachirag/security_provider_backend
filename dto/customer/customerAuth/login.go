package customerAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginCustomerReqDto struct {
	Email      string     `json:"email" bson:"email"`
	Password   string     `json:"password" bson:"password"`
	DeviceInfo DeviceInfo `json:"deviceInfo" bson:"deviceInfo"`
}

type LogoutCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type LoginGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type LoginCustomerResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"data"`
	Token    string          `json:"token"`
}

type GetStreamInfo struct {
	StreamToken string `json:"streamToken" bson:"streamToken"`
	StreamId    string `json:"streamId" bson:"streamId"`
}

type CustomerResDto struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	CustomerId    string             `json:"customerId" bson:"customerId"`
	Name          string             `json:"name" bson:"name"`
	Email         string             `json:"email" bson:"email"`
	Image         string             `json:"image" bson:"image"`
	PhoneNumber   PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	AppleId       string             `json:"appleId" bson:"appleId"`
	GoogleId      string             `json:"googleId" bson:"googleId"`
	HasPassword   bool               `json:"hasPassword" bson:"hasPassword"`
	GetStreamInfo GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}
