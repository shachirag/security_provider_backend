package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"
	stripedetailsHandler "security_provider_backend/handlers/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary complete payment success
// @Description complete payment success
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "booking ID"
// @Produce json
// @Success 200 {object} onsiteProtection.UpdateTimerPaymentResDto
// @Router /customer/bookings/update-timer-payment/{id} [get]
func UpdateTimePayment(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Params("id")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.UpdateTimerPaymentResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.UpdateTimerPaymentResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.UpdateTimerPaymentResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.UpdateTimerPaymentResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	totalCost := 0.0
	if booking.Assist != nil {
		totalCost += booking.Assist.TotalCost
	}
	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		totalCost += booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
	}

	// update := bson.M{"$set": bson.M{}}

	// if booking.Assist != nil {
	// 	update["$set"].(bson.M)["assist.paymentStatus"] = "success"
	// }

	// if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
	// 	update["$set"].(bson.M)["bookingTimerMain.extraTimer.paymentStatus"] = "success"
	// }

	// _, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": bookingObjIdID}, update)
	// if err != nil {
	// 	return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
	// 		Status:  false,
	// 		Message: "Failed to update payment: " + err.Error(),
	// 	})
	// }

	if totalCost <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.UpdateTimerPaymentResDto{
			Status:  false,
			Message: "Total cost must be greater than zero",
		})
	}

	_, err = stripedetailsHandler.CreatePaymentIntent(booking.Id.Hex(), booking.Type, booking.BookingId, totalCost, customer, "pendingPayment")
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.UpdateTimerPaymentResDto{
			Status:  false,
			Message: "Failed to create payment intent: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.UpdateTimerPaymentResDto{
		Status:  true,
		Message: "Payment Success",
	})
}
