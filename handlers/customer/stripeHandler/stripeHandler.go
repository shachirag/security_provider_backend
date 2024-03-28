package stripedetailsHandler

import (
	"context"
	"errors"
	"fmt"
	"os"

	"security_provider_backend/database"

	"github.com/stripe/stripe-go"

	stripe76 "github.com/stripe/stripe-go/v76"

	"github.com/stripe/stripe-go/customer"
	"github.com/stripe/stripe-go/paymentmethod"
	"github.com/stripe/stripe-go/v76/ephemeralkey"
	"github.com/stripe/stripe-go/v76/setupintent"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func UpdateCustomerSetDefaultCard(customerID, defaultPaymentMethodID string) error {

	setStripeSecretKey := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return errors.New(setStripeSecretKey)
	}
	stripe.Key = secretKey

	params := &stripe.CustomerParams{
		InvoiceSettings: &stripe.CustomerInvoiceSettingsParams{
			DefaultPaymentMethod: stripe.String(defaultPaymentMethodID),
		},
	}

	_, err := customer.Update(customerID, params)
	if err != nil {
		return errors.New("error while setting card as default ")
	}

	return nil
}

func AddDefaultCardIndb(userId primitive.ObjectID, cardId string, cardExpiryMonth int32,
	cardExpiryYear int32) error {
	update := bson.M{
		"$set": bson.M{
			"defaultCard": bson.M{
				"id":          cardId,
				"expiryMonth": cardExpiryMonth,
				"expiryYear":  cardExpiryYear,
			},
		},
	}
	filter := bson.M{"_id": userId, "isDeleted": false}
	_, err := database.GetCollection("customer").UpdateOne(context.Background(), filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			errors.New("No user found  ")
		}
		errors.New("error updating user :")

	}

	return nil
}

func CreateSetupIntent(customerId string) (string, string, error) {
	SET_STRIPE_SECRET_KEY := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return "", "", errors.New(SET_STRIPE_SECRET_KEY)
	}
	stripe76.Key = secretKey

	params := &stripe76.SetupIntentParams{
		Customer: &customerId,
		// PaymentMethodTypes: []*string{stripe76.String("card")},
		AutomaticPaymentMethods: &stripe76.SetupIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},

		// PaymentMethod:      stripe.String(defaultPaymentMethodID),
		// Confirm: stripe.Bool(true),
		// automatic_payment_methods:,
	}
	result, err := setupintent.New(params)
	if err != nil {
		return "", "", errors.New("Error while creating setupIntent")
	}

	ephemeralKeyParams := stripe76.EphemeralKeyParams{
		Customer:      &customerId,
		StripeVersion: stripe76.String("2022-11-15"),
	}
	ephemeralKey, err := ephemeralkey.New(&ephemeralKeyParams)
	if err != nil {
		return "", "", err
	}
	return result.ClientSecret, ephemeralKey.Secret, nil
}

func ListPaymentMethods(customerID string) ([]*stripe.PaymentMethodCard, []string, error) {
	// var paymentMethodID []string
	var method []string
	setStripeSecretKey := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, nil, fmt.Errorf(setStripeSecretKey)
	}

	stripe.Key = secretKey

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(customerID),
		Type:     stripe.String("card"),
	}

	iter := paymentmethod.List(params)
	var paymentMethods []*stripe.PaymentMethodCard

	for iter.Next() {
		method = append(method, iter.PaymentMethod().ID)
		// paymentMethodID = iter.PaymentMethod().ID

		paymentMethods = append(paymentMethods, iter.PaymentMethod().Card)

	}

	if err := iter.Err(); err != nil {
		return nil, nil, err
	}

	return paymentMethods, method, nil
}
