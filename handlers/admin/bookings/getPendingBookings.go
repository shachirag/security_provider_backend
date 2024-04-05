package bookingsHandler

import (
	"context"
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

var ctx = context.Background()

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
// @Success 200 {object} bookings.GetBookingsPaginationRes
// @Router /admin/bookings/get-pending-bookings [get]
func FetchPendingBookingsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "15"))

	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":        "pending",
		"paymentStatus": "initiated",
		"guardVechileInformation": bson.M{
			"$exists": false,
		},
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GetBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := bookings.BookingsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []bookings.GetBookingsRes{},
	}

	customerIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, booking.CustomerId)

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		appointmentRes := bookings.GetBookingsRes{
			Id:              booking.Id,
			BookingId:       booking.BookingId,
			Type:            booking.Type,
			GuardType:       booking.GuardType,
			SubType:         subType,
			BookingDateTime: booking.DateTime,
			CustomerName:    booking.BookingId,
			TotalAmount:     booking.Price.TotalAmount,
		}

		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	customerDetails := map[primitive.ObjectID]entity.CustomerEntity{}
	if len(customerIds) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIds}}
		customerCur, err := database.GetCollection("customer").Find(ctx, customerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetBookingsPaginationRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
		defer customerCur.Close(ctx)

		for customerCur.Next(ctx) {
			var customer entity.CustomerEntity
			err := customerCur.Decode(&customer)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetBookingsPaginationRes{
					Status:  false,
					Message: "Failed to decode customer data: " + err.Error(),
				})
			}
			customerDetails[customer.Id] = customer
		}
	}

	for i, _ := range response.BookingsRes {
		customer, exists := customerDetails[customerIds[i]]
		if exists {
			response.BookingsRes[i].CustomerName = customer.Name
		}
	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := bookings.GetBookingsPaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
