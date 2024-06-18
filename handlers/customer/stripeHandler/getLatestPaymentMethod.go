package stripedetailsHandler

import (
	"log"
	"os"
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/paymentmethod"
)

// AddLatestCardAsDefault adds the latest card as the default payment method for the customer
func AddLatestCardAsDefault(c *fiber.Ctx) error {
	log.Println("Starting AddLatestCardAsDefault handler")

	var request stripeDetailsDto.AddLatestCardAsDefaultReq
	if err := c.BodyParser(&request); err != nil {
		log.Printf("Failed to parse request body: %v\n", err)
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Parsing error: " + err.Error(),
		})
	}
	log.Printf("Parsed request: %+v\n", request)

	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		log.Println("STRIPE_SECRET_KEY environment variable is not set")
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Stripe secret key not found in environment variables",
		})
	}
	log.Println("Stripe secret key found and set")

	stripe.Key = secretKey

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(request.CustomerId),
		Type:     stripe.String("card"),
	}
	log.Printf("Listing payment methods for customer ID: %s\n", request.CustomerId)

	iter := paymentmethod.List(params)
	var latestPaymentMethod *stripe.PaymentMethod
	var cardDetails *stripe.PaymentMethodCard
	latestPayTime := int64(0)

	for iter.Next() {
		pm := iter.PaymentMethod()
		log.Printf("Checking payment method ID: %s, created at: %d\n", pm.ID, pm.Created)
		if latestPaymentMethod == nil || pm.Created > latestPayTime {
			latestPaymentMethod = pm
			cardDetails = pm.Card
			latestPayTime = pm.Created
			log.Printf("Updated latest payment method to ID: %s\n", pm.ID)
		}
	}

	if err := iter.Err(); err != nil {
		log.Printf("Error while listing payment methods: %v\n", err)
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while listing payment methods: " + err.Error(),
		})
	}

	if latestPaymentMethod == nil {
		log.Println("No payment methods found for the customer")
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "No payment methods found for the customer",
		})
	}
	log.Printf("Latest payment method ID: %s\n", latestPaymentMethod.ID)

	if err := UpdateCustomerSetDefaultCard(request.CustomerId, latestPaymentMethod.ID); err != nil {
		log.Printf("Failed to update customer with new default card: %v\n", err)
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while updating customer: " + err.Error(),
		})
	}
	log.Println("Customer default card updated successfully")

	expMonth := int32(cardDetails.ExpMonth)
	expYear := int32(cardDetails.ExpYear)
	log.Printf("Card expiry details: Month: %d, Year: %d\n", expMonth, expYear)

	if err := AddDefaultCardIndb(request.UserId, latestPaymentMethod.ID, expMonth, expYear); err != nil {
		log.Printf("Failed to add card in DB: %v\n", err)
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Failed to add card in db: " + err.Error(),
		})
	}
	log.Println("Card added to DB successfully")

	log.Println("Successfully added latest card as default")
	return c.Status(200).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
		Status:  true,
		Message: "Card added successfully!",
	})
}
