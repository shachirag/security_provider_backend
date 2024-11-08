package adminAuthentication

import (
	"errors"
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
	"go.mongodb.org/mongo-driver/mongo/options"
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

	// adminId := c.Query("adminId")
	// adminDataId, err := primitive.ObjectIDFromHex(adminId)
	// if err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
	// 		Status:  false,
	// 		Message: "Invalid admin ID",
	// 	})
	// }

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

	guards, err := processGuards(data.Guards)
	if err != nil {
		return c.Status(500).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to fetch guards data: " + err.Error(),
		})
	}

	vehicles, err := processVehicles(data.Vehicles)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by get vehicles",
		})
	}

	var update bson.M

	if status == "rejected" {
		update = bson.M{
			"$set": bson.M{
				"status":          status,
				"cancelBy.reason": data.CancelReason,
				"cancelBy.id":       adminData.Id,
				// "cancelBy.id":       adminDataId,
				"cancelBy.type":     "admin",
				"cancelBy.cancelOn": time.Now().UTC(),
				"updatedAt":         time.Now().UTC(),
			},
		}

	} else if status == "approved" {
		update = bson.M{
			"$set": bson.M{
				"status":                           status,
				"guardVechileInformation.guards":   guards,
				"guardVechileInformation.vehicles": vehicles,
				"updatedAt":                        time.Now().UTC(),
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
		if data.Guards != nil {
			for _, guard := range *data.Guards {
				if guard.Role == "leader" {
					guardId = guard.Id
					break
				}
			}
		}

		customerGuardChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), booking.CustomerId.Hex(), "Customer-Guard Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Guard channel" + err.Error(),
			})
		}

		if customerGuardChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Guard channel",
			})
		}

		guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), adminData.Id.Hex(), "Guard-Admin Channel")
		// guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), adminDataId.Hex(), "Guard-Admin Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Guard-Admin channel" + err.Error(),
			})
		}

		if guardAdminChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Guard-Admin channel",
			})
		}

		customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, booking.CustomerId.Hex(), adminData.Id.Hex(), "Customer-Admin Channel")
		// customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, booking.CustomerId.Hex(), adminDataId.Hex(), "Customer-Admin Channel")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Admin channel" + err.Error(),
			})
		}

		if customerAdminChannelId == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
				Status:  false,
				Message: "Failed to create Customer-Admin channel",
			})
		}

		channelUpdate := bson.M{
			"$set": bson.M{
				"streamChannelIds.customerAdminChannel.customerAdminChannelId": customerAdminChannelId,
				"streamChannelIds.customerGuardChannel.customerGuardChannelId": customerGuardChannelId,
				"streamChannelIds.guardAdminChannel.guardAdminChannelId":       guardAdminChannelId,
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

		utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
	}

	if status == "approved" {
		var guardIDs []primitive.ObjectID
		if data.Guards != nil {
			for _, guard := range *data.Guards {
				guardIDs = append(guardIDs, guard.Id)
			}
		}
		guardsData, err := GetGuardsByIds(guardIDs)
		if err != nil {
			return c.Status(500).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "Failed to fetch guards data: " + err.Error(),
			})
		}
		guardTitle := "Booking Assigned"
		guardBody := "Your booking has been confirmed."
		guardNotifData := map[string]string{
			"type":        "booking-confirmed",
			"bookingId":   bookingId,
			"bookingType": booking.Type,
		}

		for _, guard := range guardsData {
			if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
				utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, guardTitle, guardBody, guardNotifData, guard.Id)
			}
		}
	}

	response := adminAuth.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func processVehicles(vehiclesDto *[]adminAuth.Vehicles) ([]entity.Vehicles, error) {
	var vehicles []entity.Vehicles
	if vehiclesDto == nil {
		return vehicles, nil
	}

	var vehiclesIDs []primitive.ObjectID
	for _, vehicle := range *vehiclesDto {
		vehiclesIDs = append(vehiclesIDs, vehicle.Id)
	}

	vehiclesData, err := GetVehiclesByIds(vehiclesIDs)
	if err != nil {
		return nil, err
	}

	for _, vehicleData := range vehiclesData {
		var role string
		for _, vehicle := range *vehiclesDto {
			if vehicle.Id == vehicleData.Id {
				role = vehicle.Role
				break
			}
		}
		vehicle := entity.Vehicles{
			Id:          vehicleData.Id,
			Image:       vehicleData.Car.Image,
			AssetNumber: vehicleData.Car.AssetNumber,
			Role:        role,
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, nil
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

func GetVehiclesByIds(vehicleIds []primitive.ObjectID) ([]*entity.VehicleEntity, error) {
	vehicleColl := database.GetCollection("vehicle")
	filter := bson.M{"_id": bson.M{"$in": vehicleIds}}
	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})

	cursor, err := vehicleColl.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var vehicles []*entity.VehicleEntity

	for cursor.Next(ctx) {
		var vehicle entity.VehicleEntity
		if err := cursor.Decode(&vehicle); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, &vehicle)
	}

	if len(vehicles) == 0 {
		return nil, errors.New("failed to get vehicles")
	}

	return vehicles, nil
}

func processGuards(guardsDto *[]adminAuth.Guards) ([]entity.Guards, error) {
	var guards []entity.Guards
	if guardsDto == nil {
		return guards, nil
	}

	var guardIDs []primitive.ObjectID
	for _, guard := range *guardsDto {
		guardIDs = append(guardIDs, guard.Id)
	}

	guardsData, err := GetGuardsByIds(guardIDs)
	if err != nil {
		return nil, err
	}

	for _, guardData := range guardsData {

		var role string
		for _, guard := range *guardsDto {
			if guard.Id == guardData.Id {
				role = guard.Role
				break
			}
		}

		guard := entity.Guards{
			Id:        guardData.Id,
			FirstName: guardData.FirstName,
			LastName:  guardData.LastName,
			Image:     guardData.Image,
			Email:     guardData.Email,
			PhoneNumber: entity.PhoneNumber{
				DialCode:    guardData.PhoneNumber.DialCode,
				Number:      guardData.PhoneNumber.Number,
				CountryCode: guardData.PhoneNumber.CountryCode,
			},
			Role: role,
		}
		guards = append(guards, guard)
	}
	return guards, nil
}

// package adminAuthentication

// import (
// 	"errors"
// 	"fmt"
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/admin/adminAuth"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils"

// 	getStreamChatHandler "security_provider_backend/utils/getStream"
// 	"security_provider_backend/utils/websocket"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// // @Summary change booking status
// // @Tags admin bookings
// // @Description change booking status
// // @Accept json
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param admin body adminAuth.BookingStatusReqDto true "forgot password for Customer"
// // @Param bookingId query string true "booking Id"
// // @Param status query string false "change status"
// // @Produce json
// // @Success 200 {object} adminAuth.StatusResDto
// // @Router /admin/bookings/change-booking-status [put]
// func ChangeBookingStatus(c *fiber.Ctx) error {

// 	var (
// 		bookingColl = database.GetCollection("booking")
// 		data        adminAuth.BookingStatusReqDto
// 	)

// 	bookingId := c.Query("bookingId")
// 	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: "Invalid booking ID",
// 		})
// 	}

// 	adminId := c.Query("adminId")
// 	adminDataId, err := primitive.ObjectIDFromHex(adminId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: "Invalid admin ID",
// 		})
// 	}

// 	// adminData := middleware.GetMiddlewareData(c)
// 	status := c.Query("status")

// 	err = c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to parse request body: " + err.Error(),
// 		})
// 	}

// 	filter := bson.M{"_id": bookingObjID}

// 	var booking entity.BookingEntity
// 	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "Error by finding booking " + err.Error(),
// 		})
// 	}

// 	// var guardIDs []primitive.ObjectID
// 	// if data.Guards != nil {
// 	// 	for _, guard := range *data.Guards {
// 	// 		guardIDs = append(guardIDs, guard.Id)
// 	// 	}
// 	// }

// 	// var guards []entity.Guards
// 	// var guardsData []*entity.SecurityGuardEntity
// 	// if len(guardIDs) > 0 {
// 	// 	guardsData, err = GetGuardsByIds(guardIDs)
// 	// 	if err != nil {
// 	// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 	// 			Status:  false,
// 	// 			Message: "failed to get guards" + err.Error(),
// 	// 		})
// 	// 	}

// 	// 	for _, guardData := range guardsData {

// 	// 		var role string
// 	// 		if data.Guards != nil {
// 	// 			for _, guard := range *data.Guards {
// 	// 				if guard.Id == guardData.Id {
// 	// 					role = guard.Role
// 	// 					break
// 	// 				}
// 	// 			}
// 	// 		}

// 	// 		guard := entity.Guards{
// 	// 			Id:        guardData.Id,
// 	// 			FirstName: guardData.FirstName,
// 	// 			LastName:  guardData.LastName,
// 	// 			Image:     guardData.Image,
// 	// 			Email:     guardData.Email,
// 	// 			PhoneNumber: entity.PhoneNumber{
// 	// 				DialCode:    guardData.PhoneNumber.DialCode,
// 	// 				Number:      guardData.PhoneNumber.Number,
// 	// 				CountryCode: guardData.PhoneNumber.CountryCode,
// 	// 			},
// 	// 			Role: role,
// 	// 		}
// 	// 		guards = append(guards, guard)
// 	// 	}
// 	// }

// 	guards, err := processGuards(data.Guards)
// 	if err != nil {
// 		return c.Status(500).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to fetch guards data: " + err.Error(),
// 		})
// 	}

// 	// var vehiclesIDs []primitive.ObjectID
// 	// if data.Vehicles != nil {
// 	// 	for _, vehicle := range *data.Vehicles {
// 	// 		vehiclesIDs = append(vehiclesIDs, vehicle.Id)
// 	// 	}
// 	// }

// 	// var vehicles []entity.Vehicles
// 	// if len(vehiclesIDs) > 0 {
// 	// 	var vehiclesData []*entity.VehicleEntity
// 	// 	vehiclesData, err := GetVehiclesByIds(vehiclesIDs)
// 	// 	if err != nil {
// 	// 		return c.Status(500).JSON(adminAuth.ChangeAdminPasswordResDto{
// 	// 			Status:  false,
// 	// 			Message: "Failed to fetch vehicles data: " + err.Error(),
// 	// 		})
// 	// 	}

// 	// 	for _, vehicleData := range vehiclesData {

// 	// 		var role string
// 	// 		if data.Vehicles != nil {
// 	// 			for _, vehicle := range *data.Vehicles {
// 	// 				if vehicle.Id == vehicleData.Id {
// 	// 					role = vehicle.Role
// 	// 					break
// 	// 				}
// 	// 			}
// 	// 		}

// 	// 		vehicle := entity.Vehicles{
// 	// 			Id:          vehicleData.Id,
// 	// 			Image:       vehicleData.Car.Image,
// 	// 			AssetNumber: vehicleData.Car.AssetNumber,
// 	// 			Role:        role,
// 	// 		}
// 	// 		vehicles = append(vehicles, vehicle)
// 	// 	}
// 	// }

// 	vehicles, err := processVehicles(data.Vehicles)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "Error by get vehicles",
// 		})
// 	}

// 	var update bson.M

// 	if status == "rejected" {
// 		update = bson.M{
// 			"$set": bson.M{
// 				"status":          status,
// 				"cancelBy.reason": data.CancelReason,
// 				// "cancelBy.id":       adminData.Id,
// 				"cancelBy.id":       adminDataId,
// 				"cancelBy.type":     "admin",
// 				"cancelBy.cancelOn": time.Now().UTC(),
// 				"updatedAt":         time.Now().UTC(),
// 			},
// 		}

// 	} else if status == "approved" {
// 		update = bson.M{
// 			"$set": bson.M{
// 				"status":                           status,
// 				"guardVechileInformation.guards":   guards,
// 				"guardVechileInformation.vehicles": vehicles,
// 				"updatedAt":                        time.Now().UTC(),
// 			},
// 		}
// 	}

// 	result, err := bookingColl.UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "Error by update booking",
// 		})
// 	}

// 	if result.ModifiedCount == 0 {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
// 			Status:  false,
// 			Message: "No Documents were modified",
// 		})
// 	}

// 	var user entity.CustomerEntity
// 	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&user)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 			Status:  false,
// 			Message: "Error finding customer: " + err.Error(),
// 		})
// 	}

// 	if status == "approved" {
// 		guardId := primitive.ObjectID{}
// 		if data.Guards != nil {
// 			for _, guard := range *data.Guards {
// 				if guard.Role == "leader" {
// 					guardId = guard.Id
// 					break
// 				}
// 			}
// 		}

// 		var guard entity.SecurityGuardEntity
// 		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardId}).Decode(&guard)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Error finding security guard: " + err.Error(),
// 			})
// 		}

// 		customerGuardChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), booking.CustomerId.Hex(), "Customer-Guard Channel")
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Customer-Guard channel" + err.Error(),
// 			})
// 		}

// 		if customerGuardChannelId == nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Customer-Guard channel",
// 			})
// 		}

// 		// guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), adminData.Id.Hex(), "Guard-Admin Channel")
// 		guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, guardId.Hex(), adminDataId.Hex(), "Guard-Admin Channel")
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Guard-Admin channel" + err.Error(),
// 			})
// 		}

// 		if guardAdminChannelId == nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Guard-Admin channel",
// 			})
// 		}

// 		// customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, booking.CustomerId.Hex(), adminData.Id.Hex(), "Customer-Admin Channel")
// 		customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(bookingId, booking.CustomerId.Hex(), adminDataId.Hex(), "Customer-Admin Channel")
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Customer-Admin channel" + err.Error(),
// 			})
// 		}

// 		if customerAdminChannelId == nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to create Customer-Admin channel",
// 			})
// 		}

// 		channelUpdate := bson.M{
// 			"$set": bson.M{
// 				"streamChannelIds.customerAdminChannel.customerAdminChannelId": customerAdminChannelId,
// 				"streamChannelIds.customerGuardChannel.customerGuardChannelId": customerGuardChannelId,
// 				"streamChannelIds.guardAdminChannel.guardAdminChannelId":       guardAdminChannelId,
// 			},
// 		}

// 		_, err = bookingColl.UpdateOne(ctx, filter, channelUpdate)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
// 				Status:  false,
// 				Message: "Failed to update booking with channel IDs: " + err.Error(),
// 			})
// 		}
// 	}

// 	websocket.SendWebsocketBookingData(bookingObjID, true, status == "approved", false)

// 	if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
// 		var title, body string
// 		notifData := map[string]string{
// 			"bookingId":   bookingId,
// 			"bookingType": booking.Type,
// 		}

// 		if status == "rejected" {
// 			title = "Booking Cancelled"
// 			if data.CancelReason != nil {
// 				body = fmt.Sprintf("Your booking has been cancelled. Reason: %v.", *data.CancelReason)
// 				notifData["reason"] = *data.CancelReason
// 			}
// 			notifData["type"] = "booking-cancelled"
// 		} else if status == "approved" {
// 			title = "Booking Confirmed"
// 			body = "Your booking has been confirmed."
// 			notifData["type"] = "booking-confirmed"
// 		}

// 		utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, booking.CustomerId)
// 	}

// 	if status == "approved" {

// 		guardTitle := "Booking Assigned"
// 		guardBody := "Your booking has been confirmed."
// 		guardNotifData := map[string]string{
// 			"type":        "booking-confirmed",
// 			"bookingId":   bookingId,
// 			"bookingType": booking.Type,
// 		}

// 		for _, guard := range guardsData {
// 			if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
// 				utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, guardTitle, guardBody, guardNotifData, guard.Id)
// 			}
// 		}
// 	}

// 	response := adminAuth.StatusResDto{
// 		Status:  true,
// 		Message: "Success",
// 	}

// 	return c.Status(fiber.StatusOK).JSON(response)
// }
