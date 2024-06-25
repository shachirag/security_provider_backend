package adminAuthentication

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary change booking status
// @Tags admin bookings
// @Description change booking status
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body adminAuth.BookingStatusReqDto true "forgot password for Customer"
// @Param bookingId query string true "booking Id"
// @Param status query string false "change status"
// @Produce json
// @Success 200 {object} adminAuth.StatusResDto
// @Router /admin/bookings/change-booking-status [put]
func ChangeBookingStatus(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        adminAuth.BookingStatusReqDto
	)

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	adminData := middleware.GetMiddlewareData(c)
	status := c.Query("status")

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	filter := bson.M{"_id": bookingObjID}

	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	var update bson.M

	if status == "rejected" {
		update = bson.M{
			"$set": bson.M{
				"status":            status,
				"cancelBy.reason":   data.CancelReason,
				"cancelBy.id":       adminData.Id,
				"cancelBy.type":     "admin",
				"cancelBy.cancelOn": time.Now().UTC(),
				"updatedAt":         time.Now().UTC(),
			},
		}

	} else if status == "approved" {
		update = bson.M{
			"$set": bson.M{
				"status": status,
				"guardVechileInformation": bson.M{
					"guardId":   data.GuardId,
					"vehicleId": data.VehicleId,
				},
				"updatedAt": time.Now().UTC(),
			},
		}
	}

	result, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by update booking",
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "No Documents were modified",
		})
	}

	var user entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Error finding customer: " + err.Error(),
		})
	}

	if status == "rejected" {
		websocket.SendWebsocketBookingData(bookingObjID, true, false, false)

		title := "Booking Cancelled"
		body := ""
		if data.CancelReason != nil {
			body = fmt.Sprintf("Your booking has been cancelled. Reason: %v.", *data.CancelReason)
		}

		notifData := map[string]string{
			"type":      "booking-cancelled",
			"bookingId": bookingId,
		}
		if data.CancelReason != nil {
			notifData["reason"] = *data.CancelReason
		}

		err = utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Error sending notification to customer: " + err.Error(),
			})
		}

	} else if status == "approved" {
		websocket.SendWebsocketBookingData(bookingObjID, true, true, false)

		title := "Booking Confirmed"
		body := "Your booking has been confirmed."

		notifData := map[string]string{
			"type":      "booking-confirmed",
			"bookingId": bookingId,
		}

		err = utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Error sending notification to customer: " + err.Error(),
			})
		}

		if booking.GuardVechileInformation != nil {
			var guard entity.SecurityGuardEntity
			err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": booking.GuardVechileInformation.GuardId}).Decode(&guard)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Error finding security guard: " + err.Error(),
				})
			}

			guardTitle := "Booking Assigned"
			guardBody := "Your booking has been confirmed."
			guardNotifData := map[string]string{
				"type":      "booking-completed",
				"bookingId": bookingId,
			}

			err = utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, guardTitle, guardBody, guardNotifData, guard.Id)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Error sending notification to guard: " + err.Error(),
				})
			}
		}

	}

	response := adminAuth.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
