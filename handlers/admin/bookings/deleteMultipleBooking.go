package bookingsHandler

import (
	"context"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete multiple bookings
// @Tags admin bookings
// @Description change booking statusdelete multiple bookings
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body adminAuth.DeleteMultipleBookingsReqDto true "delete multiple bookings"
// @Produce json
// @Success 200 {object} adminAuth.DeleteMultipleBookingsResDto
// @Router /admin/bookings/delete-multiple-bookings [delete]
func DeleteMultipleBookings(c *fiber.Ctx) error {
	var (
		ctx  = context.Background()
		data adminAuth.DeleteMultipleBookingsReqDto
	)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	if len(data.BookingIds) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "No booking IDs provided",
		})
	}

	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"bookingId": bson.M{"$in": data.BookingIds},
		"isDeleted": false,
	}

	cursor, err := bookingColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to fetch bookings: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookings []entity.BookingEntity
	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to decode bookings: " + err.Error(),
		})
	}

	if _, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"isDeleted": true}}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to delete bookings: " + err.Error(),
		})
	}

	customerIdMap := make(map[primitive.ObjectID]bool)
	for _, booking := range bookings {
		customerIdMap[booking.CustomerId] = true
	}

	var customerIds []primitive.ObjectID
	for id := range customerIdMap {
		customerIds = append(customerIds, id)
	}

	customerColl := database.GetCollection("customer")
	customerCursor, err := customerColl.Find(ctx, bson.M{"_id": bson.M{"$in": customerIds}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to fetch customer device info: " + err.Error(),
		})
	}
	defer customerCursor.Close(ctx)

	var customers []entity.CustomerEntity
	if err := customerCursor.All(ctx, &customers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.DeleteMultipleBookingsResDto{
			Status:  false,
			Message: "Failed to decode customers: " + err.Error(),
		})
	}

	for _, customer := range customers {
		if customer.DeviceInfo.Token != "" && customer.DeviceInfo.Type != "" {
			title := "Bookings Deleted"
			body := fmt.Sprintf("Your booking(s) have been deleted. Reason: %v.", data.DeleteReason)

			notifData := map[string]string{
				"type":   "booking-deleted",
				"reason": data.DeleteReason,
			}

			utils.SendNotificationToUser(customer.DeviceInfo.Token, customer.DeviceInfo.Type, title, body, notifData, customer.Id)
		}
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.DeleteMultipleBookingsResDto{
		Status:  true,
		Message: "Bookings deleted successfully",
	})
}
