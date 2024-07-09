// package adminAuthentication

// import (
// 	"fmt"
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/admin/adminAuth"
// 	middleware "security_provider_backend/dto/middleware"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils"
// 	getStreamChatHandler "security_provider_backend/utils/getStream"
// 	"security_provider_backend/utils/websocket"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func ChangeBookingStatus(c *fiber.Ctx) error {
// 	bookingObjID, status, data, adminData, err := parseAndValidateInput(c)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	booking, err := fetchBooking(bookingObjID)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	err = updateBookingStatus(bookingObjID, status, data, adminData)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if status == "rejected" {
// 		err = handleRejectedStatus(bookingObjID, booking, data)
// 	} else if status == "approved" {
// 		err = handleApprovedStatus(bookingObjID, booking, data, adminData)
// 	}
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(adminAuth.StatusResDto{
// 		Status:  true,
// 		Message: "Success",
// 	})
// }

// func parseAndValidateInput(c *fiber.Ctx) (primitive.ObjectID, string, adminAuth.BookingStatusReqDto, *middleware.MiddlwareDto, error) {
// 	var data adminAuth.BookingStatusReqDto

// 	bookingId := c.Query("bookingId")
// 	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
// 	if err != nil {
// 		return primitive.NilObjectID, "", data, nil, fmt.Errorf("invalid booking ID")
// 	}

// 	status := c.Query("status")
// 	if status == "" {
// 		return primitive.NilObjectID, "", data, nil, fmt.Errorf("status is required")
// 	}

// 	if err := c.BodyParser(&data); err != nil {
// 		return primitive.NilObjectID, "", data, nil, fmt.Errorf("failed to parse request body: %v", err)
// 	}

// 	adminData := middleware.GetMiddlewareData(c)

// 	return bookingObjID, status, data, &adminData, nil
// }

// func fetchBooking(bookingObjID primitive.ObjectID) (*entity.BookingEntity, error) {
// 	var booking entity.BookingEntity
// 	filter := bson.M{"_id": bookingObjID}
// 	err := database.GetCollection("booking").(ctx, filter).Decode(&booking)
// 	if err != nil {
// 		return nil, fmt.Errorf("error finding booking: %v", err)
// 	}
// 	return &booking, nil
// }

// func updateBookingStatus(bookingObjID primitive.ObjectID, status string, data adminAuth.BookingStatusReqDto, adminData *middleware.MiddlwareDto) error {
// 	bookingColl := database.GetCollection("booking")

// 	var update bson.M
// 	if status == "rejected" {
// 		update = bson.M{
// 			"$set": bson.M{
// 				"status":            status,
// 				"cancelBy.reason":   data.CancelReason,
// 				"cancelBy.id":       adminData.Id,
// 				"cancelBy.type":     "admin",
// 				"cancelBy.cancelOn": time.Now().UTC(),
// 				"updatedAt":         time.Now().UTC(),
// 			},
// 		}
// 	} else if status == "approved" {
// 		update = bson.M{
// 			"$set": bson.M{
// 				"status": status,
// 				"guardVechileInformation": bson.M{
// 					"guardId":   data.GuardId,
// 					"vehicleId": data.VehicleId,
// 				},
// 				"updatedAt": time.Now().UTC(),
// 			},
// 		}
// 	}

// 	result, err := bookingColl.UpdateOne(ctx, bson.M{"_id": bookingObjID}, update)
// 	if err != nil {
// 		return fmt.Errorf("error updating booking: %v", err)
// 	}
// 	if result.ModifiedCount == 0 {
// 		return fmt.Errorf("no documents were modified")
// 	}
// 	return nil
// }

// func handleRejectedStatus(bookingObjID primitive.ObjectID, booking *entity.BookingEntity, data adminAuth.BookingStatusReqDto) error {
// 	websocket.SendWebsocketBookingData(bookingObjID, true, false, false)

// 	var customer entity.CustomerEntity
// 	err := database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
// 	if err != nil {
// 		return fmt.Errorf("error finding customer: %v", err)
// 	}

// 	//title := "Booking Cancelled"
// 	//body := ""
// 	//if data.CancelReason != nil {
// 	//	body = fmt.Sprintf("Your booking has been cancelled. Reason: %v.", *data.CancelReason)
// 	//}
// 	//notifData := map[string]string{
// 	//	"type":      "booking-cancelled",
// 	//	"bookingId": bookingObjID.Hex(),
// 	//}
// 	//if data.CancelReason != nil {
// 	//	notifData["reason"] = *data.CancelReason
// 	//}
// 	//err = sendCustomerNotification(customer, title, body, notifData)
// 	//if err != nil {
// 	//	return err
// 	//}

// 	return nil
// }

// func handleApprovedStatus(bookingObjID primitive.ObjectID, booking *entity.BookingEntity, data adminAuth.BookingStatusReqDto, adminData *middleware.MiddlwareDto) error {
// 	websocket.SendWebsocketBookingData(bookingObjID, true, true, false)

// 	var customer entity.CustomerEntity
// 	err := database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
// 	if err != nil {
// 		return fmt.Errorf("error finding customer: %v", err)
// 	}

// 	//title := "Booking Confirmed"
// 	//body := "Your booking has been confirmed."
// 	//notifData := map[string]string{
// 	//	"type":      "booking-confirmed",
// 	//	"bookingId": bookingObjID.Hex(),
// 	//	}
// 	//err = sendCustomerNotification(customer, title, body, notifData)
// 	//if err != nil {
// 	//	return err
// 	//}

// 	//if booking.GuardVechileInformation != nil {
// 	//var guard entity.SecurityGuardEntity
// 	//	err := database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": booking.GuardVechileInformation.GuardId}).Decode(&guard)
// 	//	if err != nil {
// 	//		return fmt.Errorf("error finding security guard: %v", err)
// 	//}

// 	//guardTitle := "Booking Assigned"
// 	//	guardBody := "Your booking has been confirmed."
// 	//guardNotifData := map[string]string{
// 	//	"type":      "booking-assigned",
// 	//	"bookingId": bookingObjID.Hex(),
// 	//	}
// 	//	err = sendGuardNotification(guard, guardTitle, guardBody, guardNotifData)
// 	///if err != nil {
// 	///	return err
// 	//}

// 	err = createAndUpdateChannels(booking, bookingObjID, data, adminData)
// 	if err != nil {
// 		return err
// 	}
// 	//}

// 	return nil
// }

// func sendCustomerNotification(customer entity.CustomerEntity, title, body string, notifData map[string]string) error {
// 	err := utils.SendNotificationToUser(customer.DeviceInfo.Token, customer.DeviceInfo.Type, title, body, notifData, customer.Id)
// 	if err != nil {
// 		return fmt.Errorf("error sending notification to customer: %v", err)
// 	}
// 	return nil
// }

// func sendGuardNotification(guard entity.SecurityGuardEntity, title, body string, notifData map[string]string) error {
// 	err := utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, title, body, notifData, guard.Id)
// 	if err != nil {
// 		return fmt.Errorf("error sending notification to guard: %v", err)
// 	}
// 	return nil
// }

// func createAndUpdateChannels(booking *entity.BookingEntity, bookingObjID primitive.ObjectID, data adminAuth.BookingStatusReqDto, adminData *middleware.MiddlwareDto) error {
// 	var (
// 		customerAdminChannelId *string
// 		customerGuardChannelId *string
// 		guardAdminChannelId    *string
// 	)

// 	customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(booking.CustomerId.Hex(), adminData.Id.Hex(), "Customer-Admin")
// 	if err != nil {
// 		return fmt.Errorf("failed to create Customer-Admin channel: %v", err)
// 	}

// 	guardId := primitive.ObjectID{}
// 	if booking.GuardVechileInformation != nil {
// 		guardId = booking.GuardVechileInformation.GuardId
// 	}
// 	customerGuardChannelId, err = getStreamChatHandler.CreateStreamGroup(booking.CustomerId.Hex(), guardId.Hex(), "Customer-Guard")
// 	if err != nil {
// 		return fmt.Errorf("failed to create Customer-Guard channel: %v", err)
// 	}

// 	guardAdminChannelId, err = getStreamChatHandler.CreateStreamGroup(guardId.Hex(), adminData.Id.Hex(), "Guard-Admin")
// 	if err != nil {
// 		return fmt.Errorf("failed to create Guard-Admin channel: %v", err)
// 	}

// 	channelUpdate := bson.M{
// 		"$set": bson.M{
// 			"streamChannelIds.customerAdminChannelId": customerAdminChannelId,
// 			"streamChannelIds.customerGuardChannelId": customerGuardChannelId,
// 			"streamChannelIds.guardAdminChannelId":    guardAdminChannelId,
// 		},
// 	}

// 	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": bookingObjID}, channelUpdate)
// 	if err != nil {
// 		return fmt.Errorf("failed to update booking with channel IDs: %v", err)
// 	}

// 	return nil
// }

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

	if status == "rejected" {
		websocket.SendWebsocketBookingData(bookingObjID, true, false, false)

		if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
			title := "Booking Cancelled"
			body := ""
			if data.CancelReason != nil {
				body = fmt.Sprintf("Your booking has been cancelled. Reason: %v.", *data.CancelReason)
			}

			notifData := map[string]string{
				"type":        "booking-cancelled",
				"bookingId":   bookingId,
				"bookingType": booking.Type,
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
		}

	} else if status == "approved" {

		websocket.SendWebsocketBookingData(bookingObjID, true, true, false)
		if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {

			title := "Booking Confirmed"
			body := "Your booking has been confirmed."

			notifData := map[string]string{
				"type":        "booking-confirmed",
				"bookingId":   bookingId,
				"bookingType": booking.Type,
			}

			err = utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Error sending notification to customer: " + err.Error(),
				})
			}
		}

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

	response := adminAuth.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
