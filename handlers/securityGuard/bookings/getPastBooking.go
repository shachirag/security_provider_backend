package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get bookings
// @Tags guard bookings
// @Description Get bookings
// @Produce json
// @Success 200 {object} guardBookings.PastBookingResData
// @Router /guard/bookings/get-past-bookings [get]
func GetPastBookings(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": bson.M{
			"$in": []string{"completed", "rejected"},
		},
		"guardVechileInformation.guardId": guardData.Id,
		"cancelBy.type":                   "guard",
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PastBookingResData{
			Status:  false,
			Message: "Failed to fetch past booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	customerIds := []primitive.ObjectID{}
	var bookingData []guardBookings.GetPastBookingRes
	for cursor.Next(ctx) {
		var guard entity.BookingEntity
		if err := cursor.Decode(&guard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PastBookingResData{
				Status:  false,
				Message: "Failed to decode past bookings data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, guard.CustomerId)

		bookingData = append(bookingData, guardBookings.GetPastBookingRes{
			Id:              guard.Id,
			Type:            guard.Type,
			BookingDateTime: guard.DateTime,
			TotalAmount:     guard.Price.TotalAmount,
			Status:          guard.Status,
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIds) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.PastBookingResData{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}

		for i, _ := range bookingData {
			customer, exists := customerDetails[customerIds[i]]
			if exists {
				bookingData[i].Customer.Id = customer.Id
				bookingData[i].Customer.Name = customer.Name
				bookingData[i].Customer.Image = customer.Image
			}
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.PastBookingResData{
			Status:  true,
			Message: "No Past Bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.PastBookingResData{
		Status:  true,
		Message: "Successfully fetched Past Bookings",
		Data:    bookingData,
	})
}
