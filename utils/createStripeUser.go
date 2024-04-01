package utils

import (
	"errors"
	"os"

	"security_provider_backend/entity"

	stripego "github.com/stripe/stripe-go/v75"
	"github.com/stripe/stripe-go/v75/customer"
)

func CreateStripeUser(
	user *entity.CustomerEntity,
) (string, error) {
	SET_STRIPE_SECRET_KEY := "Set STRIPE_SECRET_KEY environment variable"

	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return "", errors.New(SET_STRIPE_SECRET_KEY)
	}

	stripego.Key = secretKey
	customerId := ""
	// paymentMethod := "pm_card_visa"
	if StringIsEmpty(user.CustomerId) {
		customerParams := &stripego.CustomerParams{
			Name: &user.Name,
			// Address: &stripego.AddressParams{
			// 	Line1: &user.Location.AddressLong,
			// 	Line2: &user.Location.AddressShort,
			// 	// Line2: stripego.String(""),
			// },
			// PaymentMethod: stripego.String(paymentMethod),
			Email: &user.Email,
		}
		customer, err := customer.New(customerParams)
		if err != nil {
			return "", err
		}

		customerId = customer.ID
	} else {
		customerId = user.CustomerId
	}

	return customerId, nil
}
