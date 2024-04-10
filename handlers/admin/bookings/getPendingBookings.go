package bookingsHandler

import (
	"context"
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-pending-bookings [get]
func FetchPendingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":        "pending",
		"paymentStatus": "initiated",
		// "guardVechileInformation": bson.M{
		// 	"$exists": false,
		// },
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

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:              booking.Id,
			BookingId:       booking.BookingId,
			Type:            booking.Type,
			GuardType:       booking.GuardType,
			SubType:         &subType,
			BookingDateTime: &booking.DateTime,
			TotalAmount:     &booking.Price.TotalAmount,
			Customer:        bookings.Customer{},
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
