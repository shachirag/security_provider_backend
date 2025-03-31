package stripedetailsHandler

import (
	"errors"
	"fmt"
	"os"
	"security_provider_backend/entity"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
)

func CreatePaymentIntent(
	bookingId string,
	pendingPaymentTypeBookingId string,
	amount float64,
	user entity.CustomerEntity,
	intentType string,
	// guardStripeAccountId string,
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
			"bookingId": bookingId,
			"type":      intentType,
		}
	} else if intentType == "pendingPayment" {
		myMap = map[string]string{
			"bookingId":       bookingId,
			"actualBookingId": pendingPaymentTypeBookingId,
			"type":            intentType,
		}
	}

	// totalAmount := int64(amount * 100)
	// guardAmount := totalAmount * 20 / 100
	// platformAmount := totalAmount - guardAmount

	var piParams = stripe.PaymentIntentParams{
		PaymentMethod: &defaultCard,
		Amount:        stripe.Int64(int64(amount * 100)),
		Customer:      &user.CustomerId,
		Currency:      stripe.String(string(stripe.CurrencyUSD)),
		// PaymentMethodTypes: []*string{stripe.String("card")},
		Confirm:    stripe.Bool(true),
		OffSession: stripe.Bool(true),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
		Description: stripe.String(fmt.Sprintf("BookingID: %v", bookingId)),
		Metadata:    myMap,
		// Shipping: &stripe.ShippingDetailsParams{
		// 	Name: stripe.String(user.Name),
		// 	Address: &stripe.AddressParams{
		// 		Country: &address,
		// 	},
		// },
	}

	// if guardStripeAccountId != "" {
	// 	piParams.TransferData = &stripe.PaymentIntentTransferDataParams{
	// 		Amount:      stripe.Int64(guardAmount),
	// 		Destination: stripe.String(guardStripeAccountId),
	// 	}
	// }

	pi, err := paymentintent.New(&piParams)
	if err != nil {
		return "", err
	}

	return pi.ID, nil
}
