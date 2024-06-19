package stripedetailsHandler

import (
	"fmt"
	"os"
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/paymentmethod"
)

func AddLatestCardAsDefault(c *fiber.Ctx) error {
	var request stripeDetailsDto.AddLatestCardAsDefaultReq
	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Parsing error: " + err.Error(),
		})
	}

	userDetails, err := GetUserDetailsByID(request.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  false,
			Message: "failed to get user data" + err.Error(),
		})
	}

	var setStripeSecretKey = "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return fmt.Errorf(setStripeSecretKey)
	}

	stripe.Key = secretKey

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(userDetails.CustomerId),
		Type:     stripe.String("card"),
	}

	iter := paymentmethod.List(params)
	var latestPaymentMethod *stripe.PaymentMethod
	var cardDetails *stripe.PaymentMethodCard
	latesPayTime := time.Now().Unix()
	for iter.Next() {
		pm := iter.PaymentMethod()
		if latestPaymentMethod == nil || pm.Created >= latesPayTime {
			latestPaymentMethod = pm
			cardDetails = pm.Card
		}
	}

	if err := iter.Err(); err != nil {
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while listing payment methods: " + err.Error(),
		})
	}

	if latestPaymentMethod == nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "No payment methods found for the customer",
		})
	}

	if err := UpdateCustomerSetDefaultCard(userDetails.CustomerId, latestPaymentMethod.ID); err != nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while updating customer: " + err.Error(),
		})
	}

	expMonth := int32(cardDetails.ExpMonth)
	expYear := int32(cardDetails.ExpYear)

	if err := AddDefaultCardIndb(request.UserId, latestPaymentMethod.ID, expMonth, expYear); err != nil {
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Failed to add card in db: " + err.Error(),
		})
	}

	return c.Status(200).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
		Status:  true,
		Message: "Card added successfully!",
	})
}
