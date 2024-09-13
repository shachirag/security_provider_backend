package adminAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginAdminReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginAdminResDto struct {
	Status   bool         `json:"status"`
	Message  string       `json:"message"`
	Customer *AdminResDto `json:"data"`
	Token    string       `json:"token"`
}

type AdminUnreadCountsResDto struct {
	Status               bool   `json:"status"`
	Message              string `json:"message"`
	UnreadCounts         int64  `json:"unreadCounts"`
	LocationUnreadCounts int64  `json:"locationUnreadCounts"`
}

type GetStreamInfo struct {
	StreamToken string `json:"streamToken" bson:"streamToken"`
	StreamId    string `json:"streamId" bson:"streamId"`
}

type AdminResDto struct {
	Id            primitive.ObjectID `json:"id" bson:"_id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	Image         string             `json:"image" bson:"image"`
	GetStreamInfo GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`

	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}
