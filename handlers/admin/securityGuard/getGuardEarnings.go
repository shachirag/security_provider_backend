package securityGuardHandler

import (
	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch guard completed bookings
// @Description Fetch guard completed bookings
// @Tags admin securityGuard
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guardId query string true "guard ID"
// @Produce json
// @Success 200 {object} securityGuard.GuardEarningBookingRes
// @Router /admin/securityGuard/get-guard-completed-bookings [get]
func FetchGuardCompletedBookings(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	guardId := c.Query("guardId")

	guardObjId, err := primitive.ObjectIDFromHex(guardId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.GuardEarningBookingRes{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	filter := bson.M{
		"status":                          "completed",
		"guardVechileInformation.guardId": guardObjId,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GuardEarningBookingRes{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []securityGuard.CompletedBookings
	var customerIDs []primitive.ObjectID
	var vehicleIDs []primitive.ObjectID

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GuardEarningBookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		if booking.GuardVechileInformation != nil {
			vehicleIDs = append(vehicleIDs, booking.GuardVechileInformation.VehicleId)
		}

		bookingData = append(bookingData, securityGuard.CompletedBookings{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			Status:             booking.Status,
			CompletedOn:        booking.CompletedBookingDateTime,
			Earnings:           0,
			VehicleInformation: securityGuard.VehicleInformation{},
			Customer:           securityGuard.Customer{},
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIDs) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GuardEarningBookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}

		for i, _ := range bookingData {
			customer, exists := customerDetails[customerIDs[i]]
			if exists {
				bookingData[i].Customer.Name = customer.Name
				bookingData[i].Customer.Id = customer.Id
			}
		}
	}

	var vehicleDetails map[primitive.ObjectID]entity.VehicleEntity
	if len(vehicleIDs) > 0 {
		vehicleDetails, err = dataAccess.FetchVehicleDetails(vehicleIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GuardEarningBookingRes{
				Status:  false,
				Message: "Failed to fetch vehicle details: " + err.Error(),
			})
		}

		for i, _ := range bookingData {

			vehicle, exists := vehicleDetails[vehicleIDs[i]]
			if exists {
				bookingData[i].VehicleInformation.Id = vehicle.Id
				bookingData[i].VehicleInformation.CarNumber = vehicle.Car.CarNumber
				bookingData[i].VehicleInformation.Image = vehicle.Car.Image
			}
		}
	}

	guardAssignedBookingCount := getGuardAssignedBookingCount(guardObjId)

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(securityGuard.GuardEarningBookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(securityGuard.GuardEarningBookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data: securityGuard.GetGuardEarningBookingRes{
			Counts: securityGuard.Counts{
				TotalEarnings:     0,
				BookingsCompleted: int64(len(bookingData)),
				BookingsAssigned:  guardAssignedBookingCount,
			},
			CompletedBookings: bookingData,
		},
	})
}

func getGuardAssignedBookingCount(guardId primitive.ObjectID) int64 {
	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":                          bson.M{"$in": []string{"approved", "ongoing"}},
		"guardVechileInformation.guardId": guardId,
	}

	count, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return 0
	}

	return count
}
