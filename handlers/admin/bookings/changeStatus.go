package bookingsHandler

import (
	"errors"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"time"

	getStreamChatHandler "security_provider_backend/utils/getStream"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	adminData := middleware.GetMiddlewareData(c)
	status := c.Query("status")

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	filter := bson.M{"bookingId": bookingId, "isDeleted": false}

	cursor, err := database.GetCollection("booking").Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by finding bookings: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookings []entity.BookingEntity
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "Error decoding booking: " + err.Error(),
			})
		}
		bookings = append(bookings, booking)
	}

	if err := cursor.Err(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Cursor error: " + err.Error(),
		})
	}

	if bookings[0].Type == "Security Ride Share" && status == "approved" {
		var mainGuardId primitive.ObjectID
		if data.Guards != nil {
			for _, guard := range *data.Guards {
				if guard.Role == "leader" {
					mainGuardId = guard.Id
					break
				}
			}
		}

		var mainGuardData entity.SecurityGuardEntity
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": mainGuardId}).Decode(&mainGuardData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "Error by finding security Guard " + err.Error(),
			})
		}

		if mainGuardData.StripeDetails == nil || mainGuardData.StripeDetails.ConnectedAccount == nil || !mainGuardData.StripeDetails.ConnectedAccount.IsOnboard {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "security guard does not have a valid Stripe account linked. Please onboard the guard before assigning the booking",
			})
		}
	}

	var maxGuards int64
	if bookings[0].Type == "Onsite Protection" && bookings[0].OnSiteLocation != nil {
		maxGuards = bookings[0].OnSiteLocation.NoOfGuards
	} else if bookings[0].Type == "Entourage" {
		if bookings[0].Price.Entourage != nil {
			if bookings[0].Price.Entourage.Package != nil {
				maxGuards = bookings[0].Price.Entourage.Package.GuardsAssigned
			}
			if bookings[0].Price.Entourage.NonPackage != nil {
				maxGuards = bookings[0].Price.Entourage.NonPackage.NoOfGuards
			}
		}
	}

	if maxGuards > 0 && data.Guards != nil {
		assignedGuards := int64(len(*data.Guards))
		if assignedGuards != maxGuards {
			return c.Status(fiber.StatusBadRequest).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: fmt.Sprintf("You must assign exactly %d guards for this booking. Currently assigned: %d.", maxGuards, assignedGuards),
			})
		}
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
				"cancelBy.id":     adminData.Id,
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

	result, err := bookingColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by updating bookings",
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "No Documents were modified",
		})
	}

	firstBooking := bookings[0]

	var user entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": firstBooking.CustomerId}).Decode(&user)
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

		var bookingIDs []primitive.ObjectID
		for _, booking := range bookings {
			bookingIDs = append(bookingIDs, booking.Id)
		}

		var bulkOps []mongo.WriteModel

		for _, bookingID := range bookingIDs {
			customerGuardChannelId, err := getStreamChatHandler.CreateStreamGroup(
				bookingID.Hex(),
				guardId.Hex(),
				firstBooking.CustomerId.Hex(),
				"Customer-Guard Channel",
			)
			if err != nil || customerGuardChannelId == nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Failed to create Customer-Guard channel for booking: " + bookingID.Hex(),
				})
			}

			guardAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(
				bookingID.Hex(),
				guardId.Hex(),
				adminData.Id.Hex(),
				"Guard-Admin Channel",
			)
			if err != nil || guardAdminChannelId == nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Failed to create Guard-Admin channel for booking: " + bookingID.Hex(),
				})
			}

			customerAdminChannelId, err := getStreamChatHandler.CreateStreamGroup(
				bookingID.Hex(),
				firstBooking.CustomerId.Hex(),
				adminData.Id.Hex(),
				"Customer-Admin Channel",
			)
			if err != nil || customerAdminChannelId == nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Failed to create Customer-Admin channel for booking: " + bookingID.Hex(),
				})
			}

			channelUpdate := bson.M{
				"$set": bson.M{
					"streamChannelIds.customerAdminChannel.customerAdminChannelId": customerAdminChannelId,
					"streamChannelIds.customerGuardChannel.customerGuardChannelId": customerGuardChannelId,
					"streamChannelIds.guardAdminChannel.guardAdminChannelId":       guardAdminChannelId,
				},
			}

			bulkOps = append(bulkOps, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"_id": bookingID}).
				SetUpdate(channelUpdate))
		}

		if len(bulkOps) > 0 {
			_, err := bookingColl.BulkWrite(ctx, bulkOps, options.BulkWrite().SetOrdered(false))
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
					Status:  false,
					Message: "Failed to update bookings with channel IDs",
				})
			}
		}
	}

	for _, booking := range bookings {
		websocket.SendWebsocketBookingData(booking.Id, true, status == "approved", false)
	}

	if user.DeviceInfo.Token != "" && user.DeviceInfo.Type != "" {
		var title, body string
		notifData := map[string]string{
			"bookingId":   bookings[0].Id.Hex(),
			"bookingType": firstBooking.Type,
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

		utils.SendNotificationToUser(user.DeviceInfo.Token, user.DeviceInfo.Type, title, body, notifData, firstBooking.CustomerId)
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
			"bookingId":   bookings[0].Id.Hex(),
			"bookingType": firstBooking.Type,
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
			Name:        vehicleData.Car.Make,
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
