package stripeDetailsDto

import (
	"github.com/stripe/stripe-go"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CardDetailsRes struct {
	Status   bool               `json:"status"`
	Message  string             `json:"message"`
	Response SetupIntentDetails `json:"setupIntentDetails"`
}

type CardDetailsReq struct {
	UserId primitive.ObjectID `json:"userId"`
}

type CheckCardDetailsReq struct {
	UserId primitive.ObjectID `json:"userId"`
}

type AddCardDetailsReq struct {
	UserId primitive.ObjectID `json:"userId"`
}

type SetupIntentDetails struct {
	CardStatus   string `json:"cardStatus"`
	CustomerId   string `json:"customerId"`
	ClientSecret string `json:"clientSecret"`
	Ephemeralkey string `json:"ephemeralkey"`
}
type CardListRes struct {
	Status   bool                   `json:"status"`
	Message  string                 `json:"message"`
	Response *[]PaymentMethodStruct `json:"paymentMethodStruct"`
}
type PaymentMethodStruct struct {
	PaymentMethodCard stripe.PaymentMethodCard `json:"paymentMethodCard"`
	IsDefault         bool                     `json:"isDefault"`
	PaymentMethodId   string                   `json:"paymentMethodId"`
}

type DeleteCard struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
type DeleteCardReq struct {
	CardID string             `json:"cardID"`
	UserID primitive.ObjectID `json:"userID"`
}

type SetCardDefaultReq struct {
	UserId          primitive.ObjectID `json:"userId"`
	CardID          string             `json:"cardID"`
	CardExpiryMonth int32              `json:"cardExpiryMonth"`
	CardExpiryYear  int32              `json:"cardExpiryYear"`
}
type ResumeSubscription struct {
	UserId     primitive.ObjectID `json:"userId"`
	CustomerId string             `json:"customerId"`
	BookingId  primitive.ObjectID `json:"bookingId"`
}
type ResumeSubscriptionRes struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
type SetCardDefaultRes struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type AddLatestCardAsDefaultReq struct {
	UserId primitive.ObjectID `json:"userId"`
}
type AddLatestCardAsDefaultRes struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	// Response SetupIntentDetails `json:"setupIntentDetails"`
}
