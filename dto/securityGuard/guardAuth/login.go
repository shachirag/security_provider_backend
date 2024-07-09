package guardAuthorization

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginGuardReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginGuardResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type LoginVerifyOtpReqDto struct {
	Email      string     `json:"email" bson:"email"`
	EnteredOTP string     `json:"otp" bson:"otp"`
	DeviceInfo DeviceInfo `json:"deviceInfo" bson:"deviceInfo"`
}

type DeviceInfo struct {
	Token string `json:"token"`
	Type  string `json:"type"`
}

type LoginVerifyOtpResDto struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    GetGuardRes `json:"data"`
	Token   string      `json:"token"`
}

type GetStreamInfo struct {
	StreamToken string `json:"streamToken" bson:"streamToken"`
	StreamId    string `json:"streamId" bson:"streamId"`
}

type GetGuardRes struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	PhoneNumber   PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Image         string             `json:"image" bson:"image"`
	GetStreamInfo GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}

type GuardResDto struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    GetGuardRes `json:"data"`
}
