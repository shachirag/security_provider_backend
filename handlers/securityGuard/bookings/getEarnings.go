package guardBookingHandler

import (
	"context"
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get bookings by datewise
// @Tags guard bookings
// @Description Get bookings by datewise
// @Produce json
// @Success 200 {object} guardBookings.GetEarningsDetailResDto
// @Router /guard/bookings/get-earning-bookings [get]
func GetBookingsByDateWise(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
	)

	guardData := middleware.GetMiddlewareData(c)
	ctx := context.Background()

	filter := bson.M{
		"status":                          "completed",
		"guardVechileInformation.guardId": guardData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.GetEarningsDetailResDto{
			Status:  false,
			Message: "Failed to fetch earnings booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var totalEarnings float64
	bookingData := make(map[string][]guardBookings.Bookings)

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.GetEarningsDetailResDto{
				Status:  false,
				Message: "Failed to decode earnings bookings data: " + err.Error(),
			})
		}

		totalEarnings += booking.Price.TotalAmount

		if booking.CompletedBookingDateTime != nil {
			date := booking.CompletedBookingDateTime.Format("2006-01-02")
			bookingData[date] = append(bookingData[date], guardBookings.Bookings{
				Id:        booking.Id,
				BookingId: booking.BookingId,
				Type:      booking.Type,
				Amount:    booking.Price.TotalAmount,
			})
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.GetEarningsDetailResDto{
			Status:  true,
			Message: "No Earnings Bookings data found.",
		})
	}

	var groupedBookings []guardBookings.BookingsCompletedByDateWise
	for date, bookings := range bookingData {
		groupedBookings = append(groupedBookings, guardBookings.BookingsCompletedByDateWise{
			Date:     date,
			Bookings: bookings,
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.GetEarningsDetailResDto{
		Status:  true,
		Message: "Successfully fetched Earnings",
		Data: []guardBookings.GetGuardEarningsDto{
			{
				TotalEarnings:               totalEarnings,
				BookingsCompletedByDateWise: groupedBookings,
			},
		},
	})
}
