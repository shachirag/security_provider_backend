package websockets

import "go.mongodb.org/mongo-driver/bson/primitive"

type NormalGuardSocketDataDto struct {
	Status               string                  `json:"status" bson:"status"`
	OngoingSatus         string                  `json:"ongoingStatus" bson:"ongoingStatus"`
	IsMainGuard          bool                    `json:"isMainGuard" bson:"isMainGuard"`
	SecurityGuardDetails *[]SecurityGuardDetails `json:"securityGuardDetails,omitempty" bson:"securityGuardDetails,omitempty"`
	// IsSendNormalGuardSocket          bool                             `json:"isSendNormalGuardSocket,omitempty" bson:"isSendNormalGuardSocket,omitempty"`
}

type SecurityGuardDetails struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	Image     string             `json:"image" bson:"image"`
	Email     string             `json:"email" bson:"email"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Role      string             `json:"role" bson:"role"`
}
