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

func CreateGuardStripeUser(
	user *entity.SecurityGuardEntity,
) (string, error) {
	SET_STRIPE_SECRET_KEY := "Set STRIPE_SECRET_KEY environment variable"

	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return "", errors.New(SET_STRIPE_SECRET_KEY)
	}

	stripego.Key = secretKey
	customerId := ""
	// paymentMethod := "pm_card_visa"
	name := user.FirstName + " " + user.LastName
	if StringIsEmpty(user.StripeDetails.StripeCustomerId) {
		customerParams := &stripego.CustomerParams{
			Name: &name,
			// PaymentMethod: stripego.String(paymentMethod),
			Email: &user.Email,
		}
		customer, err := customer.New(customerParams)
		if err != nil {
			return "", err
		}

		customerId = customer.ID
	} else {
		customerId = user.StripeDetails.StripeCustomerId
	}

	return customerId, nil
}
