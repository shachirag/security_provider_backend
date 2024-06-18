package commonApis

import (
	// Added to use context for MongoDB operations
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get past bookings
// @Tags customer booking
// @Description Get past bookings
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} commonApis.PastBookingResData
// @Router /customer/bookings/get-past-bookings [get]
func GetPastBookings(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
	)

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": bson.M{
			"$in": []string{"completed", "rejected"},
		},
		"customerId": customerData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
			Status:  false,
			Message: "Failed to fetch past booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []commonApis.GetPastBookingRes
	guardMap := make(map[primitive.ObjectID]entity.BookingEntity) // Mapping guard IDs to their bookings

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
				Status:  false,
				Message: "Failed to decode past bookings data: " + err.Error(),
			})
		}

		var durationTime int64
		if booking.Price.DurationPrice != nil {
			durationTime = booking.Price.DurationPrice.DurationInHour
		}

		var distanceInKm float64
		if booking.Price.DistancePrice != nil {
			distanceInKm = booking.Price.DistancePrice.DistanceInKm
		}

		// Prepare the booking data
		bookingData = append(bookingData, commonApis.GetPastBookingRes{
			Id:              booking.Id,
			Type:            booking.Type,
			SubType:         booking.SubType,
			BookingDateTime: booking.DateTime,
			TotalAmount:     booking.Price.TotalAmount,
			Status:          booking.Status,
			GuardType:       &booking.GuardType,
			DurationInHour:  &durationTime,
			DistanceInKm:    &distanceInKm,
		})

		// If there's guard vehicle information, map the guard ID to the booking
		if booking.GuardVechileInformation != nil {
			guardMap[booking.GuardVechileInformation.GuardId] = booking
		}
	}

	// Fetch guard details if there are any guard IDs
	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardMap) > 0 {
		guardIds := make([]primitive.ObjectID, 0, len(guardMap))
		for guardId := range guardMap {
			guardIds = append(guardIds, guardId)
		}

		guardDetails, err = dataAccess.FetchGuardDetails(guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}

		// Map the guard details back to the booking data
		for i := range bookingData {
			booking := bookingData[i]
			if guardInfo, exists := guardMap[booking.Id]; exists {
				if guard, ok := guardDetails[guardInfo.GuardVechileInformation.GuardId]; ok {
					bookingData[i].Guard.Id = guard.Id
					bookingData[i].Guard.FirstName = guard.FirstName
					bookingData[i].Guard.LastName = guard.LastName
					bookingData[i].Guard.Image = guard.Image
				}
			}
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.PastBookingResData{
			Status:  true,
			Message: "No Past Bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.PastBookingResData{
		Status:  true,
		Message: "Successfully fetched Past Bookings",
		Data:    bookingData,
	})
}
