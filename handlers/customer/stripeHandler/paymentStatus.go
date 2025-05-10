package stripedetailsHandler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/webhook"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const EVENT_PAYMENT_FAILED = "payment_intent.payment_failed"
const EVENT_PAYMENT_SUCCESS = "payment_intent.succeeded"
const EVENT_PAYMENT_AMOUNT_CAPTURED_UPDATED = "payment_intent.amount_capturable_updated"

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

	fmt.Println(string(c.Request().Body()))
	stripe.Key = secretKey

	var payload = c.Body()
	var stripeSig = c.Get("Stripe-Signature")

	event, err := webhook.ConstructEventWithOptions(payload, stripeSig, endpointSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Error verifying webhook signature: " + err.Error(),
		})
	}
	switch event.Type {
	case EVENT_PAYMENT_FAILED:
		// fmt.Println("Payment failed ⛔")

		var pi stripe.PaymentIntent
		err = json.Unmarshal(event.Data.Raw, &pi)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error parsing webhook JSON: " + err.Error(),
			})
		}

		if pi.Metadata["type"] == "booking" {
			err = updatePaymentStatusNew("failed", pi.Metadata["bookingId"])
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "Error : " + err.Error(),
				})
			}
		} else if pi.Metadata["type"] == "pendingPayment" {
			err = updatePaymentAssistMainTimerStatusNew("failed", pi.Metadata["bookingId"])
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "Error : " + err.Error(),
				})
			}
		}

	case EVENT_PAYMENT_SUCCESS:
		// fmt.Println("Payment success ✅")

		var pi stripe.PaymentIntent
		err = json.Unmarshal(event.Data.Raw, &pi)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error parsing webhook JSON: " + err.Error(),
			})
		}

		if pi.Metadata["type"] == "booking" {
			err := updatePaymentStatusNew("success", pi.Metadata["bookingId"])
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "Error : " + err.Error(),
				})
			}
		} else if pi.Metadata["type"] == "pendingPayment" {
			err := updatePaymentAssistMainTimerStatusNew("success", pi.Metadata["bookingId"])
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "Error : " + err.Error(),
				})
			}
		}
	case EVENT_PAYMENT_AMOUNT_CAPTURED_UPDATED:
		var pi stripe.PaymentIntent
		err = json.Unmarshal(event.Data.Raw, &pi)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Error parsing webhook JSON: " + err.Error(),
			})
		}

		if pi.Metadata["type"] == "booking" && pi.Metadata["bookingType"] == "Security Ride Share" {
			err = updatePaymentStatusNew("paymentHold", pi.Metadata["bookingId"])
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "Error : " + err.Error(),
				})
			}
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
	var filter = bson.M{
		"bookingId": bookingId,
		"isDeleted": false,
	}

	var update = bson.M{
		"$set": bson.M{"paymentStatus": status},
	}

	_, err := database.GetCollection("booking").UpdateMany(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}

func updatePaymentAssistMainTimerStatusNew(status string, bookingId string) error {

	bookingObjId, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return err
	}

	var filter = bson.M{"_id": bookingObjId}
	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return err
	}

	var update bson.M

	switch {
	case booking.Assist != nil && booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil:
		update = bson.M{
			"$set": bson.M{
				"assist.paymentStatus":                      status,
				"bookingTimerMain.extraTimer.paymentStatus": status,
			},
		}
	case booking.Assist != nil && booking.BookingTimerMain == nil:
		update = bson.M{
			"$set": bson.M{
				"assist.paymentStatus": status,
			},
		}
	case booking.Assist == nil && booking.BookingTimerMain != nil:
		update = bson.M{
			"$set": bson.M{
				"bookingTimerMain.extraTimer.paymentStatus": status,
			},
		}
	default:
		update = bson.M{
			"$set": bson.M{
				"bookingTimerMain.extraTimer.paymentStatus": "failed",
				"assist.paymentStatus":                      "failed",
			},
		}
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
