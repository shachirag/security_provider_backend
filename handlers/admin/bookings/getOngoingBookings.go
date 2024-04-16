package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-ongoing-bookings [get]
func FetchOngoingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	// filter := bson.M{
	// 	"status": "pending",
	// }

	filter := bson.M{
		"status": bson.M{
			"$in": []string{"Ongoing Pickup", "Ongoing Destination"},
		},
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

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			Type:               booking.Type,
			GuardType:          booking.GuardType,
			SubType:            &subType,
			OngoingStatus:      &booking.OngoingStatus,
			Customer:           bookings.Customer{},
			VehicleInformation: &bookings.VehicleInformation{},
			GuardInformation:   &bookings.GuardInformation{},
		})
	}

	customerDetails := map[primitive.ObjectID]entity.CustomerEntity{}
	if len(customerIDs) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIDs}}
		customerCur, err := database.GetCollection("customer").Find(ctx, customerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
		defer customerCur.Close(ctx)

		for customerCur.Next(ctx) {
			var customer entity.CustomerEntity
			err := customerCur.Decode(&customer)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
					Status:  false,
					Message: "Failed to decode customer data: " + err.Error(),
				})
			}
			customerDetails[customer.Id] = customer
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}

	guardDetails := map[primitive.ObjectID]entity.SecurityGuardEntity{}
	if len(guardIds) > 0 {
		guardFilter := bson.M{"_id": bson.M{"$in": guardIds}}
		guardCur, err := database.GetCollection("securityGuard").Find(ctx, guardFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}
		defer guardCur.Close(ctx)

		for guardCur.Next(ctx) {
			var guard entity.SecurityGuardEntity
			err := guardCur.Decode(&guard)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
					Status:  false,
					Message: "Failed to decode guard data: " + err.Error(),
				})
			}
			guardDetails[guard.Id] = guard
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

	vehicleDetails := map[primitive.ObjectID]entity.VehicleEntity{}
	if len(vehicleIds) > 0 {
		vehicleFilter := bson.M{"_id": bson.M{"$in": vehicleIds}}
		vehicleCur, err := database.GetCollection("vehicle").Find(ctx, vehicleFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch vehicle details: " + err.Error(),
			})
		}
		defer vehicleCur.Close(ctx)

		for vehicleCur.Next(ctx) {
			var vehicle entity.VehicleEntity
			err := vehicleCur.Decode(&vehicle)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
					Status:  false,
					Message: "Failed to decode vehicle data: " + err.Error(),
				})
			}
			vehicleDetails[vehicle.Id] = vehicle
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

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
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
