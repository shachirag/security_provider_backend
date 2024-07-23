package adminAuthentication

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	getStreamChatHandler "security_provider_backend/utils/getStream"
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

	if status == "approved" {
		guardId := primitive.ObjectID{}
		if data.GuardId != nil {
			guardId = *data.GuardId
		}

		var guard entity.SecurityGuardEntity
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardId}).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Error finding security guard: " + err.Error(),
			})
		}

		customerGuardChannelId, err := getStreamChatHandler.CreateStreamGroup(guardId.Hex(), booking.CustomerId.Hex(), "Customer-Guard Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Guard channel" + err.Error(),
			})
		}

		if customerGuardChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Guard channel" + err.Error(),
			})
		}

		guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(guardId.Hex(), adminData.Id.Hex(), "Guard-Admin Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Guard-Admin channel" + err.Error(),
			})
		}

		if guardAdminChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Guard-Admin channel" + err.Error(),
			})
		}

		customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(booking.CustomerId.Hex(), adminData.Id.Hex(), "Customer-Admin Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Admin channel" + err.Error(),
			})
		}

		if customerAdminChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Admin channel" + err.Error(),
			})
		}

		channelUpdate := bson.M{
			"$set": bson.M{
				"streamChannelIds.customerAdminChannelId": customerAdminChannelId,
				"streamChannelIds.customerGuardChannelId": customerGuardChannelId,
				"streamChannelIds.guardAdminChannelId":    guardAdminChannelId,
			},
		}

		_, err = bookingColl.UpdateOne(ctx, filter, channelUpdate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to update booking with channel IDs: " + err.Error(),
			})
		}
	}

	websocket.SendWebsocketBookingData(bookingObjID, true, status == "approved", false)

	if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
		var title, body string
		notifData := map[string]string{
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		if status == "rejected" {
			title = "Booking Cancelled"
			if data.CancelReason != nil {
				body = fmt.Sprintf("Your booking has been cancelled. Reason: %v.", *data.CancelReason)
				notifData["reason"] = *data.CancelReason
			}
			notifData["type"] = "booking-cancelled"
		} else if status == "approved" {
			title = "Booking Confirmed"
			body = "Your booking has been confirmed."
			notifData["type"] = "booking-confirmed"
		}

		err = utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Error sending notification to customer: " + err.Error(),
			})
		}
	}

	if status == "approved" {
		guardId := *data.GuardId

		var guard entity.SecurityGuardEntity
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardId}).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Error finding security guard: " + err.Error(),
			})
		}

		if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
			guardTitle := "Booking Assigned"
			guardBody := "Your booking has been confirmed."
			guardNotifData := map[string]string{
				"type":        "booking-confirmed",
				"bookingId":   bookingId,
				"bookingType": booking.Type,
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
