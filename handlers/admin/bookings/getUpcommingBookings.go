package bookingsHandler

import (
	"math"
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Produce json
// @Success 200 {object} bookings.GetUpcommingBookingsPaginationRes
// @Router /admin/bookings/get-upcoming-bookings [get]
func FetchUpcomingBookingsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "15"))

	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":        "approved",
		"paymentStatus": "initiated",
		"guardVechileInformation": bson.M{
			"$exists": true,
		},
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GetUpcommingBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := bookings.UpcommingBookingsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []bookings.GetUpcommingBookingsRes{},
	}

	customerIds := []primitive.ObjectID{}
	guardIds := []primitive.ObjectID{}
	vehicleIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, booking.CustomerId)

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
			vehicleIds = append(vehicleIds, booking.GuardVechileInformation.VehicleId)
		}

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		appointmentRes := bookings.GetUpcommingBookingsRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			Type:               booking.Type,
			GuardType:          booking.GuardType,
			SubType:            subType,
			BookingDateTime:    booking.DateTime,
			CustomerName:       booking.BookingId,
			GuardInformation:   bookings.GuardInformation{},
			VehicleInformation: bookings.VehicleInformation{},
		}

		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	customerDetails := map[primitive.ObjectID]entity.CustomerEntity{}
	if len(customerIds) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIds}}
		customerCur, err := database.GetCollection("customer").Find(ctx, customerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
		defer customerCur.Close(ctx)

		for customerCur.Next(ctx) {
			var customer entity.CustomerEntity
			err := customerCur.Decode(&customer)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
					Status:  false,
					Message: "Failed to decode customer data: " + err.Error(),
				})
			}
			customerDetails[customer.Id] = customer
		}
	}

	for i, _ := range response.BookingsRes {
		if i < len(customerIds) {
			customer, exists := customerDetails[customerIds[i]]
			if exists {
				response.BookingsRes[i].CustomerName = customer.Name
			}
		}
	}

	guardDetails := map[primitive.ObjectID]entity.SecurityGuardEntity{}
	if len(guardIds) > 0 {
		guardFilter := bson.M{"_id": bson.M{"$in": guardIds}}
		guardCur, err := database.GetCollection("securityGuard").Find(ctx, guardFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}
		defer guardCur.Close(ctx)

		for guardCur.Next(ctx) {
			var guard entity.SecurityGuardEntity
			err := guardCur.Decode(&guard)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
					Status:  false,
					Message: "Failed to decode guard data: " + err.Error(),
				})
			}
			guardDetails[guard.Id] = guard
		}
	}

	for i, _ := range response.BookingsRes {
		if i < len(guardIds) {
			guard, exists := guardDetails[guardIds[i]]
			if exists {
				response.BookingsRes[i].GuardInformation.Id = guard.Id
				response.BookingsRes[i].GuardInformation.FirstName = guard.FirstName
				response.BookingsRes[i].GuardInformation.LastName = guard.LastName
				response.BookingsRes[i].GuardInformation.Image = guard.Image
			}
		}
	}

	vehicleDetails := map[primitive.ObjectID]entity.VehicleEntity{}
	if len(vehicleIds) > 0 {
		vehicleFilter := bson.M{"_id": bson.M{"$in": vehicleIds}}
		vehicleCur, err := database.GetCollection("vehicle").Find(ctx, vehicleFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
				Status:  false,
				Message: "Failed to fetch vehicle details: " + err.Error(),
			})
		}
		defer vehicleCur.Close(ctx)

		for vehicleCur.Next(ctx) {
			var vehicle entity.VehicleEntity
			err := vehicleCur.Decode(&vehicle)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
					Status:  false,
					Message: "Failed to decode vehicle data: " + err.Error(),
				})
			}
			vehicleDetails[vehicle.Id] = vehicle
		}
	}

	for i, _ := range response.BookingsRes {
		if i < len(guardIds) {
			vehicle, exists := vehicleDetails[vehicleIds[i]]
			if exists {
				response.BookingsRes[i].VehicleInformation.Id = vehicle.Id
				response.BookingsRes[i].VehicleInformation.CarNumber = vehicle.Car.CarNumber
				response.BookingsRes[i].VehicleInformation.Image = vehicle.Car.Image
			}
		}
	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetUpcommingBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := bookings.GetUpcommingBookingsPaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
