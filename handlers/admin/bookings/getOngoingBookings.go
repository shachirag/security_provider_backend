package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-ongoing-bookings [get]
func FetchOngoingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status": "ongoing",
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []bookings.GetBookingRes
	var customerIDs []primitive.ObjectID
	var guardIds []primitive.ObjectID
	var vehicleIds []primitive.ObjectID

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
			vehicleIds = append(vehicleIds, booking.GuardVechileInformation.VehicleId)
		}

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		var adminTotalUnreadMessaegs int32
		var adminTotalUnreadLocations int32
		var adminPendingMessages int32

		if booking.Chat.GuardAdminChatRoom != nil {
			adminTotalUnreadMessaegs = booking.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
			adminPendingMessages = booking.Chat.GuardAdminChatRoom.AdminPendingMessaegs
			adminTotalUnreadLocations = booking.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
		}

		var customerAdminChatAdminTotalUnreadMessages int32
		var customerAdminChatAdminPendingMessages int32
		if booking.Chat.CustomerAdminChatRoom != nil {
			customerAdminChatAdminPendingMessages = booking.Chat.CustomerAdminChatRoom.AdminPendingMessaegs
			customerAdminChatAdminTotalUnreadMessages = booking.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs
		}

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:            booking.Id,
			BookingId:     booking.BookingId,
			Type:          booking.Type,
			GuardType:     booking.GuardType,
			Status:        booking.Status,
			SubType:       &subType,
			OngoingStatus: &booking.OngoingStatus,
			GuardAdminChatRoom: &bookings.GuardAdminChatRoom{
				AdminTotalUnreadMessages:  adminTotalUnreadMessaegs,
				AdminTotalUnreadLocations: adminTotalUnreadLocations,
				AdminPendingMessaegs:      adminPendingMessages,
			},
			CustomerAdminChatRoom: &bookings.CustomerAdminChatRoom{
				AdminTotalUnreadMessages: customerAdminChatAdminTotalUnreadMessages,
				AdminPendingMessaegs:     customerAdminChatAdminPendingMessages,
			},
			Customer:           bookings.Customer{},
			VehicleInformation: &bookings.VehicleInformation{},
			GuardInformation:   &bookings.GuardInformation{},
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIDs) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}

	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardIds) > 0 {
		guardDetails, err = dataAccess.FetchGuardDetails(guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		if i < len(guardIds) {
			guard, exists := guardDetails[guardIds[i]]
			if exists {
				if bookingData[i].GuardInformation != nil {
					bookingData[i].GuardInformation.Id = guard.Id
					bookingData[i].GuardInformation.FirstName = guard.FirstName
					bookingData[i].GuardInformation.LastName = guard.LastName
					bookingData[i].GuardInformation.Image = guard.Image
				}
			}
		}
	}

	var vehicleDetails map[primitive.ObjectID]entity.VehicleEntity
	if len(vehicleIds) > 0 {
		vehicleDetails, err = dataAccess.FetchVehicleDetails(vehicleIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch vehicle details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		if i < len(vehicleIds) {
			vehicle, exists := vehicleDetails[vehicleIds[i]]
			if exists {
				if bookingData[i].VehicleInformation != nil {
					bookingData[i].VehicleInformation.Id = vehicle.Id
					bookingData[i].VehicleInformation.CarNumber = vehicle.Car.CarNumber
					bookingData[i].VehicleInformation.Image = vehicle.Car.Image
				}
			}
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
