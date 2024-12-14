package stripedetailsHandler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"security_provider_backend/database"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/webhook"
	"go.mongodb.org/mongo-driver/bson"
)

const EVENT_PAYMENT_FAILED = "payment_intent.payment_failed"
const EVENT_PAYMENT_SUCCESS = "payment_intent.succeeded"

var ctx = context.Background()

func PaymentIntentStatusWebhookNew(c *fiber.Ctx) error {
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Set STRIPE_SECRET_KEY environment variable",
		})
	}

	endpointSecret, hasEndpointSecret := os.LookupEnv("STRIPE_PAYMENT_INTENT")
	if !hasEndpointSecret {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Set STRIPE_PAYMENT_INTENT environment variable",
		})
	}
	fmt.Println("35", endpointSecret)
	stripe.Key = secretKey

	var payload = c.Body()
	var stripeSig = c.Get("Stripe-Signature")

	event, err := webhook.ConstructEventWithOptions(payload, stripeSig, endpointSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		fmt.Println("45", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Error verifying webhook signature: " + err.Error(),
		})
	}

	switch event.Type {
	case EVENT_PAYMENT_FAILED:
		fmt.Println("Payment failed ⛔")

		var pi stripe.PaymentIntent
		err = json.Unmarshal(event.Data.Raw, &pi)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error parsing webhook JSON: " + err.Error(),
			})
		}

		err = updatePaymentStatusNew("failed", pi.Metadata["bookingId"])
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error : " + err.Error(),
			})
		}

	case EVENT_PAYMENT_SUCCESS:
		fmt.Println("Payment success ✅")

		var pi stripe.PaymentIntent
		err = json.Unmarshal(event.Data.Raw, &pi)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error parsing webhook JSON: " + err.Error(),
			})
		}

		err := updatePaymentStatusNew("success", pi.Metadata["bookingId"])
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error : " + err.Error(),
			})
		}

	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Unknown event type: " + event.Type,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Success",
	})
}

func updatePaymentStatusNew(status string, bookingId string) error {
	var filter = bson.M{"bookingId": bookingId}

	var update = bson.M{
		"$set": bson.M{"paymentStatus": status},
	}

	_, err := database.GetCollection("booking").UpdateMany(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
