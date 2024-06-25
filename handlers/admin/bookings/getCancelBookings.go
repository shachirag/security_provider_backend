package bookingsHandler

import (
	"math"
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Produce json
// @Success 200 {object} bookings.GetCancelledBookingsPaginationRes
// @Router /admin/bookings/get-cancelled-bookings [get]
func FetchCancelledBookingsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "15"))

	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status": "rejected",
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GetCancelledBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := bookings.CancelledBookingsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []bookings.GetBookingRes{},
	}

	customerIds := []primitive.ObjectID{}
	guardIds := []primitive.ObjectID{}
	vehicleIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, booking.CustomerId)

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
			vehicleIds = append(vehicleIds, booking.GuardVechileInformation.VehicleId)
		}

		var cancelTime time.Time
		if booking.CancelBy != nil {
			cancelTime = booking.CancelBy.CancelOn
		}

		appointmentRes := bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			Status:             booking.Status,
			Customer:           bookings.Customer{},
			VehicleInformation: &bookings.VehicleInformation{},
			GuardInformation:   &bookings.GuardInformation{},
			CancelOn:           &cancelTime,
		}

		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIds) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range response.BookingsRes {
		if i < len(customerIds) {
			customer, exists := customerDetails[customerIds[i]]
			if exists {
				response.BookingsRes[i].Customer.Name = customer.Name
				response.BookingsRes[i].Customer.Id = customer.Id
			}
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

	for i, _ := range response.BookingsRes {
		if i < len(guardIds) {
			guard, exists := guardDetails[guardIds[i]]
			if exists {
				if response.BookingsRes[i].GuardInformation != nil {
					response.BookingsRes[i].GuardInformation.Id = guard.Id
					response.BookingsRes[i].GuardInformation.FirstName = guard.FirstName
					response.BookingsRes[i].GuardInformation.LastName = guard.LastName
					response.BookingsRes[i].GuardInformation.Image = guard.Image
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

	for i, _ := range response.BookingsRes {
		if i < len(vehicleIds) {
			vehicle, exists := vehicleDetails[vehicleIds[i]]
			if exists {
				if response.BookingsRes[i].VehicleInformation != nil {
					response.BookingsRes[i].VehicleInformation.Id = vehicle.Id
					response.BookingsRes[i].VehicleInformation.CarNumber = vehicle.Car.CarNumber
					response.BookingsRes[i].VehicleInformation.Image = vehicle.Car.Image
				}
			}
		}
	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := bookings.GetCancelledBookingsPaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
