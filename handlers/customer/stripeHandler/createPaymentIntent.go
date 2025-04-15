package stripedetailsHandler

import (
	"errors"
	"fmt"
	"os"
	"security_provider_backend/entity"

	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
)

func CreatePaymentIntent(
	bookingId string,
	bookingType string,
	pendingPaymentTypeBookingId string,
	amount float64,
	user entity.CustomerEntity,
	intentType string,
) (string, error) {
	var SET_STRIPE_SECRET_KEY = "Set STRIPE_SECRET_KEY environment variable"
	// var SET_STRIPE_PUBLISHABLE_KEY = "Set STRIPE_PUBLISHABLE_KEY environment variable"

	var secretKey, hasSecretKey = os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return "", errors.New(SET_STRIPE_SECRET_KEY)
	}

	// var publishableKey, hasPublishableKey = os.LookupEnv("STRIPE_PUBLISHABLE_KEY")
	// if !hasPublishableKey {
	// 	return "", "", "", "", "", errors.New(SET_STRIPE_PUBLISHABLE_KEY)
	// }

	stripe.Key = secretKey
	fmt.Println(amount)
	// var ephemeralKeyParams = stripe.EphemeralKeyParams{
	// 	Customer:      &customerId,
	// 	StripeVersion: stripe.String("2022-11-15"),
	// }
	// ephemeralKey, err := ephemeralkey.New(&ephemeralKeyParams)
	// if err != nil {
	// 	return "", "", "", "", "", err
	// }

	var defaultCard string
	if user.DefaultCard != nil {
		defaultCard = user.DefaultCard.Id
	} else {
		return "", errors.New(" this user has no default card")
	}

	myMap := map[string]string{}
	if intentType == "booking" {
		myMap = map[string]string{
			"bookingId":   bookingId,
			"bookingType": bookingType,
			"type":        intentType,
		}
	} else if intentType == "pendingPayment" {
		myMap = map[string]string{
			"bookingId":       bookingId,
			"bookingType":     bookingType,
			"actualBookingId": pendingPaymentTypeBookingId,
			"type":            intentType,
		}
	}

	var piParams stripe.PaymentIntentParams
	if bookingType == "Security Ride Share" && intentType == "booking" {
		piParams = stripe.PaymentIntentParams{
			PaymentMethod: &defaultCard,
			Amount:        stripe.Int64(int64(amount * 100)),
			Customer:      &user.CustomerId,
			Currency:      stripe.String(string(stripe.CurrencyUSD)),
			Confirm:       stripe.Bool(true),
			OffSession:    stripe.Bool(true),
			AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
				Enabled: stripe.Bool(true),
			},
			CaptureMethod: stripe.String("manual"),
			Description:   stripe.String(fmt.Sprintf("BookingID: %v - Payment on hold: 20%% to guard, 80%% to admin upon completion", bookingId)),
			Metadata:      myMap,
		}
	} else {
		piParams = stripe.PaymentIntentParams{
			PaymentMethod: &defaultCard,
			Amount:        stripe.Int64(int64(amount * 100)),
			Customer:      &user.CustomerId,
			Currency:      stripe.String(string(stripe.CurrencyUSD)),
			Confirm:       stripe.Bool(true),
			OffSession:    stripe.Bool(true),
			AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
				Enabled: stripe.Bool(true),
			},
			Description: stripe.String(fmt.Sprintf("BookingID: %v - Full payment to admin, no hold", bookingId)),
			Metadata:    myMap,
		}
	}

	pi, err := paymentintent.New(&piParams)
	if err != nil {
		return "", err
	}

	return pi.ID, nil
}
