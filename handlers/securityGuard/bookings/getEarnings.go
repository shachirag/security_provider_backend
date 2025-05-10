package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get bookings by datewise
// @Tags guard bookings
// @Description Get bookings by datewise
// @Param year query string false "year"
// @Produce json
// @Success 200 {object} guardBookings.GetEarningsDetailResDto
// @Router /guard/bookings/get-earning-bookings [get]
func GetBookingsByDateWise(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
	)

	year := c.Query("year")

	guardData := middleware.GetMiddlewareData(c)
	if guardData.Id.Hex() == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.GetEarningsDetailResDto{
			Status:  false,
			Message: "Guard Id is missing",
		})
	}

	filter := bson.M{
		"status": "completed",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	if year != "" {
		startDate, err := time.Parse("2006", year)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(guardBookings.GetEarningsDetailResDto{
				Status:  false,
				Message: "Invalid year format",
			})
		}
		endDate := startDate.AddDate(1, 0, 0).Add(-time.Nanosecond)

		filter["completedBookingDateTime"] = bson.M{
			"$gte": startDate,
			"$lt":  endDate,
		}
	}

	sortOptions := options.Find().SetSort(bson.M{"completedBookingDateTime": -1})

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
				Message: "Failed to decode booking: " + err.Error(),
			})
		}

		var guardComissionAmount *float64
		if booking.Payments != nil {
			guardComissionAmount = &booking.Payments.GuardAmount
		}

		totalEarnings += booking.Price.TotalAmount

		if booking.CompletedBookingDateTime != nil {
			date := booking.CompletedBookingDateTime.Format("2006-01-02")
			bookingData[date] = append(bookingData[date], guardBookings.Bookings{
				Id:                   booking.Id,
				BookingId:            booking.BookingId,
				Type:                 booking.Type,
				GuardComissionAmount: guardComissionAmount,
				Amount:               booking.Price.TotalAmount,
			})
		}
	}

	var groupedBookings []guardBookings.BookingsCompletedByDateWise
	for date, bookings := range bookingData {
		groupedBookings = append(groupedBookings, guardBookings.BookingsCompletedByDateWise{
			Date:     date,
			Bookings: bookings,
		})
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.GetEarningsDetailResDto{
			Status:  true,
			Message: "No bookings found",
			Data: guardBookings.GetGuardEarningsDto{
				BookingsCompletedByDateWise: []guardBookings.BookingsCompletedByDateWise{},
			},
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.GetEarningsDetailResDto{
		Status:  true,
		Message: "Successfully fetched Earnings",
		Data: guardBookings.GetGuardEarningsDto{
			TotalEarnings:               totalEarnings,
			BookingsCompletedByDateWise: groupedBookings,
		},
	})
}
