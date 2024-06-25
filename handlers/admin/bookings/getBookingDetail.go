package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch appointments detatl
// @Description Fetch appointments detatl
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "booking ID"
// @Produce json
// @Success 200 {object} bookings.BookingDetailResDto
// @Router /admin/bookings/get-booking-detail/{id} [get]
func FetchBookingById(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Params("id")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guardId := primitive.ObjectID{}
	var guard entity.SecurityGuardEntity

	if booking.GuardVechileInformation != nil {
		guardId = booking.GuardVechileInformation.GuardId
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardId}).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to get the guard: " + err.Error(),
			})
		}
	}

	var customerReview entity.CustomerReviewEntity

	customerReviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"guardId":    guardId,
	}

	if err := database.GetCollection("customerReview").FindOne(ctx, customerReviewFilter).Decode(&customerReview); err != nil {
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to find customer review: " + err.Error(),
			})
		}
	}

	var guardReview entity.GuardReviewEntity

	guardReviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"guardId":    guardId,
	}

	if err := database.GetCollection("guardReview").FindOne(ctx, guardReviewFilter).Decode(&guardReview); err != nil {
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to find guard review: " + err.Error(),
			})
		}
	}

	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Failed to get the customer: " + err.Error(),
		})
	}

	var vehicle entity.VehicleEntity
	if booking.GuardVechileInformation != nil {
		err = database.GetCollection("vehicle").FindOne(ctx, bson.M{"_id": booking.GuardVechileInformation.VehicleId}).Decode(&vehicle)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to get the vehicle: " + err.Error(),
			})
		}
	}

	cancelReason := ""
	if booking.CancelBy != nil {
		cancelReason = booking.CancelBy.Reason
	}

	bookingRes := bookings.GetBookingDetailResDto{
		Id:              booking.Id,
		Type:            booking.Type,
		GuardType:       booking.GuardType,
		TotalAmount:     booking.Price.TotalAmount,
		SubType:         booking.SubType,
		BookingDateTime: booking.CreatedAt,
		Purpose:         booking.Reason,
		SecurityGuard: &bookings.SecurityGuardDetails{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Email:     guard.Email,
			Image:     guard.Image,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
		},
		Customer: bookings.CustomerInfo{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
			Email: customer.Email,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
		},
		VehicleInformation: &bookings.VehicleInfo{
			Id:        vehicle.Id,
			CarNumber: vehicle.Car.CarNumber,
		},
		CustomerFeedback: &bookings.Feedback{
			Rating:      customerReview.Rating,
			Description: customerReview.Description,
		},
		GuardFeedback: &bookings.Feedback{
			Rating:      guardReview.Rating,
			Description: guardReview.Description,
		},
		CancelReason: &cancelReason,
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingDetailResDto{
		Status:   true,
		Message:  "Booking Detail Fetched Successfully",
		Customer: bookingRes,
	})
}
