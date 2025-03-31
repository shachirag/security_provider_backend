package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SecurityGuardEntity struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	FirstName         string             `json:"firstName" bson:"firstName"`
	LastName          string             `json:"lastName" bson:"lastName"`
	PhoneNumber       PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Email             string             `json:"email" bson:"email"`
	Password          string             `json:"password" bson:"password"`
	Qualifications    []Qualifications   `json:"qualifications" bson:"qualifications"`
	Address           string             `json:"address" bson:"address"`
	TotalUnreadCounts int64              `json:"totalUnreadCounts" bson:"totalUnreadCounts"`
	Image             string             `json:"image" bson:"image"`
	IsDeleted         bool               `json:"isDeleted" bson:"isDeleted"`
	Reviews           Reviews            `json:"reviews" bson:"reviews"`
	IdProofs          []string           `json:"idProofs" bson:"idProofs"`
	IsAvailable       bool               `json:"isAvailable" bson:"isAvailable"`
	DeviceInfo        DeviceInfo         `json:"deviceInfo" bson:"deviceInfo"`
	StripeDetails     *StripeDetails     `json:"stripeDetails,omitempty" bson:"stripeDetails,omitempty"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
	GetStreamInfo     GetStreamInfo      `json:"getStreamInfo" bson:"getStreamInfo"`
}

type StripeDetails struct {
	StripeCustomerId string            `bson:"stripeCustomerId"`
	ConnectedAccount *ConnectedAccount `bson:"connectedAccount,omitempty"`
}

type ConnectedAccount struct {
	DefaultConnectedAccount     string  `bson:"defaultConnectedAccount"`
	IsOnboard                   bool    `bson:"isOnboard"`
	ExternalAccountStatus       bool    `bson:"externalAccountStatus"`
	ExternalAccountChangeReason *string `bson:"externalAccountChangeReason,omitempty"`
	MccNum                      string  `bson:"mccNum"`
}

type Qualifications struct {
	Name     string `json:"name" bson:"name"`
	Document string `json:"document" bson:"document"`
}

type Address struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type Reviews struct {
	TotalReviews int32   `json:"totalReviews" bson:"totalReviews"`
	AvgRating    float64 `json:"avgRating" bson:"avgRating"`
}

type IdProofs struct {
	License       string `json:"license" bson:"license"`
	IdentityProof string `json:"identityProof" bson:"identityProof"`
}
