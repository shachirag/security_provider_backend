package guardBookingHandler

import (
	"errors"
	"fmt"
	"log"
	"os"
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
	"github.com/stripe/stripe-go/v81/transfer"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Complete booking
// @Tags guard bookings
// @Description Complete booking
// @Param bookingId query string true "booking Id"
// @Produce json
// @Success 200 {object} guardBookings.PickupDetailResDto
// @Router /guard/bookings/complete-booking [put]
func CompleteBooking(c *fiber.Ctx) error {

	bookingId := c.Query("bookingId")
	if bookingId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Booking Id is mandatary",
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	filter := bson.M{"_id": bookingObjID}

	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error by finding admin " + err.Error(),
		})
	}

	if (booking.Type == "Onsite Protection" || booking.Type == "Entourage") && booking.BookingTimerMain != nil && booking.BookingTimerMain.Status == "started" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Cannot end the trip because the customer timer is still running. Please ask the customer to stop the timer.",
		})
	}

	if (booking.Type == "Onsite Protection" || booking.Type == "Entourage") && booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil && booking.BookingTimerMain.ExtraTimer.Status == "started" {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Cannot end the trip because the extra timer is still running. Please ask the customer to stop the extra timer.",
		})
	}

	isMainGuard := false
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guardData.Id == guard.Id && guard.Role == "leader" {
				isMainGuard = true
			}
		}
	}

	guardIds := []primitive.ObjectID{}
	for _, guard := range booking.GuardVechileInformation.Guards {
		guardIds = append(guardIds, guard.Id)
	}

	var guardsData []*entity.SecurityGuardEntity
	if len(guardIds) > 0 {
		guardsData, err = GetGuardsByIds(guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "Error by finding guards " + err.Error(),
			})
		}
	}

	// vehicleIds := []primitive.ObjectID{}
	// for _, vehicle := range booking.GuardVechileInformation.Vehicles {
	// 	vehicleIds = append(vehicleIds, vehicle.Id)
	// }

	update := bson.M{
		"$set": bson.M{
			"status":                   "completed",
			"ongoingStatus":            "completed",
			"completedBookingDateTime": time.Now().UTC(),
			"updatedAt":                time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {

		result, err := database.GetCollection("booking").UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update booking")
		}

		if result.ModifiedCount == 0 {
			return nil, errors.New("no Documents were Modified")
		}

		// if booking.GuardVechileInformation != nil {

		// 	guardUpdate := bson.M{
		// 		"$set": bson.M{
		// 			"isAvailable": true,
		// 		},
		// 	}

		// 	securityGuardFilter := bson.M{"_id": bson.M{"$in": guardIds}}
		// 	_, err = database.GetCollection("securityGuard").UpdateOne(sessCtx, securityGuardFilter, guardUpdate)
		// 	if err != nil {
		// 		return nil, errors.New("failed to update Security Guard")
		// 	}

		// 	vehicleUpdate := bson.M{
		// 		"$set": bson.M{
		// 			"isAvailable": true,
		// 		},
		// 	}

		// 	if len(vehicleIds) > 0 {
		// 		vehicleFilter := bson.M{"_id": bson.M{"$in": vehicleIds}}
		// 		_, err = database.GetCollection("vehicle").UpdateOne(sessCtx, vehicleFilter, vehicleUpdate)
		// 		if err != nil {
		// 			return nil, errors.New("failed to update Vehicle")
		// 		}
		// 	}
		// }

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if booking.Type == "Security Ride Share" {
		var mainGuardId primitive.ObjectID
		if booking.GuardVechileInformation != nil {
			for _, guard := range booking.GuardVechileInformation.Guards {
				if guard.Role == "leader" {
					mainGuardId = guard.Id
					break
				}
			}
		}

		var mainGuardData entity.SecurityGuardEntity
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": mainGuardId}).Decode(&mainGuardData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "Error by finding security Guard " + err.Error(),
			})
		}

		if mainGuardData.StripeDetails == nil || mainGuardData.StripeDetails.ConnectedAccount == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "security guard does not have a valid Stripe account linked",
			})
		}

		guardStripeAccountID := mainGuardData.StripeDetails.ConnectedAccount.DefaultConnectedAccount
		totalAmount := int64(booking.Price.TotalAmount * 100)

		var securityRideShareComission entity.SecurityRideShareCommissionEntity
		err = database.GetCollection("misc").FindOne(ctx, bson.M{"_id": "securityRideShareComission"}).Decode(&securityRideShareComission)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "failed to get securityRideShareComission comission",
			})
		}

		guardAmount := float64(totalAmount) * (securityRideShareComission.GuardCommissionInPercentage / 100)
		var secretKey, hasSecretKey = os.LookupEnv("STRIPE_SECRET_KEY")
		if !hasSecretKey {
			return errors.New("set STRIPE_SECRET_KEY")
		}
		stripe.Key = secretKey
		// pi, err := paymentintent.Get(booking.Payments.PaymentIntentId, nil)
		// if err != nil {
		// 	return fmt.Errorf("Failed to retrieve PaymentIntent: %w", err)
		// }

		// If the payment has already been captured, skip capturing again
		// if pi.Status == stripe.PaymentIntentStatusSucceeded {
		// 	fmt.Println("Payment has already been captured. Skipping capture.")
		// } else {
		// Capture the payment manually if not already captured
		captureParams := &stripe.PaymentIntentCaptureParams{}
		_, err := paymentintent.Capture(booking.Payments.PaymentIntentId, captureParams)
		if err != nil {
			return fmt.Errorf("Payment capture failed: %w", err)
		}
		// fmt.Println("Payment captured successfully.")
		// }

		stripeGuardAmount := stripe.Int64(int64(guardAmount))
		transferParams := &stripe.TransferParams{
			Amount:      stripeGuardAmount,
			Currency:    stripe.String(string(stripe.CurrencyUSD)),
			Destination: stripe.String(guardStripeAccountID),
		}

		var transferID string
		var transferCreatedAt time.Time
		maxRetries := 3
		for i := 0; i < maxRetries; i++ {
			tranfer, err := transfer.New(transferParams)
			if err == nil {
				transferID = tranfer.ID
				transferCreatedAt = time.Unix(tranfer.Created, 0).UTC()
				break
			}
			log.Printf("Guard payout failed (attempt %d/%d): %v", i+1, maxRetries, err)
		}

		_, err = database.GetCollection("booking").UpdateOne(
			ctx,
			bson.M{"_id": booking.Id},
			bson.M{"$set": bson.M{"payments.guardAmountTransferId": transferID, "payments.transferCreatedAt": transferCreatedAt, "paymentStatus": "success"}},
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
				Status:  false,
				Message: "Failed to update tranfer data in booking: " + err.Error(),
			})
		}
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, false, true, false, false)
	websocket.SendNormalGuardWebsocketData(booking.Id, isMainGuard)

	var user entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error finding customer: " + err.Error(),
		})
	}

	if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
		title := "Trip Ended"
		body := "Your booking has been successfully completed. Thank you for using our service."

		notifData := map[string]string{
			"type":        "booking-completed",
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
	}

	if booking.GuardVechileInformation != nil {

		guardTitle := "Trip Ended"
		guardBody := "The booking you were assigned to has been completed successfully."
		guardNotifData := map[string]string{
			"type":        "booking-completed",
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		for _, guard := range guardsData {
			if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
				utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, guardTitle, guardBody, guardNotifData, guard.Id)
			}
		}
	}

	err = FreezeRelatedChannels(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PickupDetailResDto{
			Status:  false,
			Message: "Error freezing chat channels: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}

func FreezeRelatedChannels(booking *entity.BookingEntity) error {
	if booking.StreamChannelIds != nil {
		err := getStreamChatHandler.FrozeTheChannel(booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId)
		if err != nil {
			return fmt.Errorf("failed to freeze Customer-Admin channel: %v", err)
		}
	}

	if booking.StreamChannelIds != nil {
		err := getStreamChatHandler.FrozeTheChannel(booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId)
		if err != nil {
			return fmt.Errorf("failed to freeze Customer-Guard channel: %v", err)
		}
	}

	if booking.StreamChannelIds != nil {
		err := getStreamChatHandler.FrozeTheChannel(booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId)
		if err != nil {
			return fmt.Errorf("failed to freeze Guard-Admin channel: %v", err)
		}
	}

	return nil
}

func GetGuardsByIds(guardIds []primitive.ObjectID) ([]*entity.SecurityGuardEntity, error) {
	guardColl := database.GetCollection("securityGuard")
	filter := bson.M{"_id": bson.M{"$in": guardIds}}
	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})

	cursor, err := guardColl.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var guards []*entity.SecurityGuardEntity

	for cursor.Next(ctx) {
		var guard entity.SecurityGuardEntity
		if err := cursor.Decode(&guard); err != nil {
			return nil, err
		}
		guards = append(guards, &guard)
	}

	if len(guards) == 0 {
		return nil, errors.New("failed to get guards")
	}

	return guards, nil
}
