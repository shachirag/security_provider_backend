package securityGuard

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSecurityGuardRes struct {
	Status  bool                  `json:"status"`
	Message string                `json:"message"`
	Data    SecurityGuardResponse `json:"data"`
}

type SecurityGuardResponse struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	FirstName      string             `json:"firstName" bson:"firstName"`
	LastName       string             `json:"lastName" bson:"lastName"`
	PhoneNumber    PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Email          string             `json:"email" bson:"email"`
	Password       string             `json:"password" bson:"password"`
	Qualifications []Qualifications           `json:"qualifications" bson:"qualifications"`
	Address        string            `json:"address" bson:"address"`
	Image          string             `json:"image" bson:"image"`
	IsDeleted      bool               `json:"isDeleted" bson:"isDeleted"`
	Reviews        Reviews            `json:"reviews" bson:"reviews"`
	IdProofs       []string           `json:"idProofs" bson:"idProofs"`
	TotalEarnings  float64            `json:"totalEarnings" bson:"totalEarnings"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
}

// type Address struct {
// 	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
// 	Type        string    `json:"type" bson:"type"`
// 	Add         string    `json:"add" bson:"add"`
// }

type Qualifications struct {
	Name     string `json:"name" bson:"name"`
	Document string `json:"document" bson:"document"`
}

type Reviews struct {
	TotalReviews int32   `json:"totalReviews" bson:"totalReviews"`
	AvgRating    float64 `json:"avgRating" bson:"avgRating"`
}

type IdProofs struct {
	License       int32   `json:"license" bson:"license"`
	IdentityProof float64 `json:"identityProof" bson:"identityProof"`
}
