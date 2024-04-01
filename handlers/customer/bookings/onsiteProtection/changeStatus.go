package onsiteProtection

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary change booking status
// @Tags customer booking
// @Description change booking status
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingId query string true "booking Id"
// @Param status query string false "change status"
// @Produce json
// @Success 200 {object} onsiteProtection.StatusResDto
// @Router /customer/bookings/change-booking-status [put]
func ChangePaymentStatus(c *fiber.Ctx) error {

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.StatusResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	status := c.Query("status")

	bookingColl := database.GetCollection("booking")

	filter := bson.M{"_id": bookingObjID}

	update := bson.M{"$set": bson.M{"paymentStatus": status}}

	result, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.StatusResDto{
			Status:  false,
			Message: "Failed to change payment status: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusOK).JSON(onsiteProtection.StatusResDto{
			Status:  false,
			Message: "No documents were modified",
		})
	}

	response := onsiteProtection.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
