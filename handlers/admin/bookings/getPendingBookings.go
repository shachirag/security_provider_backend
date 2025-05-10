package bookingsHandler

import (
	"context"
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-pending-bookings [get]
func FetchPendingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	// filter := bson.M{
	// 	"status":        "pending",
	// 	"paymentStatus": "success",
	// }

	filter := bson.M{
		"status":        "pending",
		"paymentStatus": bson.M{"$in": []string{"success", "paymentHold"}},
		"isDeleted":     false,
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

	uniqueBookings := make(map[string]bool)

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		if uniqueBookings[booking.BookingId] {
			continue
		}
		uniqueBookings[booking.BookingId] = true

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		var isNeedMultipleGuard bool = false
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			if booking.OnSiteLocation.NoOfGuards > 1 {
				isNeedMultipleGuard = true
			}
		} else if booking.Type == "Entourage" {
			if booking.Price.Entourage != nil {
				if booking.Price.Entourage.NonPackage != nil {
					if booking.Price.Entourage.NonPackage.NoOfGuards > 1 {
						isNeedMultipleGuard = true
					} else {
						isNeedMultipleGuard = false
					}
				} else if booking.Price.Entourage.Package != nil {
					isNeedMultipleGuard = true
				} else {
					isNeedMultipleGuard = false
				}
			}
		} else if booking.Type == "Security Ride Share" {
			isNeedMultipleGuard = false
		}

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:                  booking.Id,
			BookingId:           booking.BookingId,
			Type:                booking.Type,
			IsNeedMultipleGuard: isNeedMultipleGuard,
			GuardType:           booking.GuardType,
			SubType:             &subType,
			BookedOn:            booking.CreatedAt,
			Status:              booking.Status,
			TotalAmount:         &booking.Price.TotalAmount,
			Customer:            bookings.Customer{},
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
