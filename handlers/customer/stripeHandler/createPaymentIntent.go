package stripedetailsHandler

import (
	"errors"
	"fmt"
	"os"

	"github.com/stripe/stripe-go/v75"
	"github.com/stripe/stripe-go/v75/paymentintent"
)

func CreatePaymentIntent(
	bookingId string,
	amount float64,
	customerId string,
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

	// var ephemeralKeyParams = stripe.EphemeralKeyParams{
	// 	Customer:      &customerId,
	// 	StripeVersion: stripe.String("2022-11-15"),
	// }
	// ephemeralKey, err := ephemeralkey.New(&ephemeralKeyParams)
	// if err != nil {
	// 	return "", "", "", "", "", err
	// }

	var piParams = stripe.PaymentIntentParams{
		Amount:             stripe.Int64(int64(amount * 100)),
		Customer:           &customerId,
		Currency:           stripe.String(string(stripe.CurrencyUSD)),
		PaymentMethodTypes: []*string{stripe.String("card")},
		// AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
		// 	Enabled: stripe.Bool(true),
		// },
		Description: stripe.String(fmt.Sprintf("BookingID: %v", bookingId)),
		Metadata: map[string]string{
			"bookingId": bookingId,
		},
	}
	pi, err := paymentintent.New(&piParams)
	if err != nil {
		return "", err
	}

	return pi.ID, nil
}
