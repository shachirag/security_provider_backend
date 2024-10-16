package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get Sales Agents
// @Tags admin bookings
// @Description Get Sales Agents
// @Produce json
// @Success 200 {object} bookings.GetAvailableGuardsVehiclesResDto
// @Router /admin/bookings/get-available-guardsVehicles [get]
func GetAvailableGuardsVehicles(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		vehicleColl       = database.GetCollection("vehicle")
	)
	filter := bson.M{"isDeleted": false, "isAvailable": true}
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := securityGuardColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
			Status:  false,
			Message: "Failed to fetch securityGuard data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var securityGuardData []bookings.AvailableGuards
	for cursor.Next(ctx) {
		var securityGuard entity.SecurityGuardEntity
		if err := cursor.Decode(&securityGuard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
				Status:  false,
				Message: "Failed to decode securityGuard data: " + err.Error(),
			})
		}
		securityGuardData = append(securityGuardData, bookings.AvailableGuards{
			Id:        securityGuard.Id,
			FirstName: securityGuard.FirstName,
			LastName:  securityGuard.LastName,
			Image:     securityGuard.Image,
			AvgRating: securityGuard.Reviews.AvgRating,
		})
	}

	vehicleCursor, err := vehicleColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
			Status:  false,
			Message: "Failed to fetch vehicle data: " + err.Error(),
		})
	}
	defer vehicleCursor.Close(ctx)

	var vehicleData []bookings.AvailableVehicles
	for vehicleCursor.Next(ctx) {
		var vehicle entity.VehicleEntity
		if err := vehicleCursor.Decode(&vehicle); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
				Status:  false,
				Message: "Failed to decode vehicle data: " + err.Error(),
			})
		}
		vehicleData = append(vehicleData, bookings.AvailableVehicles{
			Id:        vehicle.Id,
			CarName:   vehicle.Car.Model,
			CarNumber: vehicle.Car.AssetNumber,
			Image:     vehicle.Car.Image,
		})
	}

	response := bookings.GetAvailableGuardsVehiclesResDto{
		Status:  true,
		Message: "Successfully fetched available Security Guards data.",
		Data: bookings.AvailableGuardsVehiclesRes{
			AvailableGuards:   securityGuardData,
			AvailableVehicles: vehicleData,
		},
	}

	if len(securityGuardData) == 0 {
		response.Data.AvailableGuards = []bookings.AvailableGuards{}
	}
	if len(vehicleData) == 0 {
		response.Data.AvailableVehicles = []bookings.AvailableVehicles{}
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// package bookingsHandler

// import (
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/admin/bookings"
// 	"security_provider_backend/dto/middleware"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils/websocket"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// // pending messages convert to received    done
// // booking socket data send to all    done

// // @Summary Get admin counts
// // @Tags admin booking
// // @Description Get admin counts
// // @Produce json
// // @Success 200 {object} bookings.CountResDto
// // @Router /admin/bookings/get-total-unread-counts [get]
// func GetAdminTotalUnreadCounts(c *fiber.Ctx) error {

// 	adminData := middleware.GetMiddlewareData(c)

// 	var bookingColl = database.GetCollection("booking")

// 	filter := bson.M{}

// 	cursor, err := bookingColl.Find(ctx, filter)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(bookings.CountResDto{
// 				Status:  false,
// 				Message: "booking not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
// 			Status:  false,
// 			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var totalAdminUnreadMessages int32
// 	var totalAdminUnreadLocations int32

// 	// Prepare updates
// 	var updateOperations []mongo.WriteModel
// 	bookingIds := []primitive.ObjectID{}

// 	for cursor.Next(ctx) {
// 		var bookingData entity.BookingEntity
// 		if err := cursor.Decode(&bookingData); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
// 				Status:  false,
// 				Message: "Failed to decode booking data: " + err.Error(),
// 			})
// 		}

// 		if bookingData.Chat.GuardAdminChatRoom != nil {
// 			totalAdminUnreadMessages += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs
// 			totalAdminUnreadLocations += bookingData.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
// 			updateOperations = append(updateOperations, prepareUpdateOperation(bookingData.Id, "chat.guardAdminChatRoom"))
// 		}
// 		if bookingData.Chat.CustomerAdminChatRoom != nil {
// 			totalAdminUnreadMessages += bookingData.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs
// 			updateOperations = append(updateOperations, prepareUpdateOperation(bookingData.Id, "chat.customerAdminChatRoom"))
// 		}

// 		bookingIds = append(bookingIds, bookingData.Id)

// 	}

// 	if err := cursor.Err(); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
// 			Status:  false,
// 			Message: "Cursor error while iterating through bookings: " + err.Error(),
// 		})
// 	}

// 	// Bulk update chat room statuses
// 	_, err = bookingColl.BulkWrite(ctx, updateOperations)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(bookings.CountResDto{
// 			Status:  false,
// 			Message: "Failed to update message status: " + err.Error(),
// 		})
// 	}

// 	response := bookings.CountResDto{
// 		Status:  true,
// 		Message: "Admin total unread counts fetched successfully",
// 		CountRes: bookings.CountRes{
// 			AdminTotalUnreadCount:          totalAdminUnreadMessages,
// 			AdminTotalUnreadLocationsCount: totalAdminUnreadLocations,
// 		},
// 	}

// 	for _, bookingID := range bookingIds {
// 		websocket.SendWebsocketBookingData(bookingID, true, true, true)
// 	}

// 	websocket.SendWebsocketAdminCountData(adminData.Id, response.CountRes)

// 	return c.Status(fiber.StatusOK).JSON(response)
// }

// func prepareUpdateOperation(bookingID primitive.ObjectID, chatRoomPath string) *mongo.UpdateOneModel {
// 	update := bson.M{
// 		"$set": bson.M{
// 			chatRoomPath + ".messages.$[elem].status": "received",
// 		},
// 	}
// 	arrayFilters := options.ArrayFilters{
// 		Filters: []interface{}{
// 			bson.M{"elem.status": "pending"},
// 		},
// 	}

// 	return mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": bookingID}).SetUpdate(update).SetArrayFilters(arrayFilters)
// }

