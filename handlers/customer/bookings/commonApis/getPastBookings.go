package commonApis

import (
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

	// Get the MongoDB collection
	var (
		bookingColl = database.GetCollection("booking")
	)

	// Extract customer data from middleware
	customerData := middleware.GetMiddlewareData(c)
	if customerData.Id.IsZero() {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.PastBookingResData{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	// Filter for completed or rejected bookings for the customer
	filter := bson.M{
		"status": bson.M{
			"$in": []string{"completed", "rejected"},
		},
		"customerId": customerData.Id,
	}

	// Sorting options: most recent bookings first
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	// Fetch bookings from MongoDB
	cursor, err := bookingColl.Find(c.Context(), filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
			Status:  false,
			Message: "Failed to fetch past booking data: " + err.Error(),
		})
	}
	defer cursor.Close(c.Context())

	// Prepare to store fetched bookings and guard details mapping
	var bookingData []commonApis.GetPastBookingRes
	guardIds := []primitive.ObjectID{}

	// Process each booking document
	for cursor.Next(c.Context()) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
				Status:  false,
				Message: "Failed to decode past bookings data: " + err.Error(),
			})
		}

		// Check and set duration and distance if available
		var durationTime int64
		if booking.Price.DurationPrice != nil {
			durationTime = booking.Price.DurationPrice.DurationInHour
		}

		var distanceInKm float64
		if booking.Price.DistancePrice != nil {
			distanceInKm = booking.Price.DistancePrice.DistanceInKm
		}

		// Add booking data to the response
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

		// If GuardVehicleInformation is present, map the guardId to the booking
		if booking.GuardVechileInformation != nil && !booking.GuardVechileInformation.GuardId.IsZero() {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
		}
	}

	// Fetch guard details if there are any guard IDs to process
	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardIds) > 0 {

		// Fetch details of guards based on the guard IDs collected
		guardDetails, err = dataAccess.FetchGuardDetails(guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}

		// Map the fetched guard details back to the booking data
		for i := range bookingData {
			guard, exists := guardDetails[guardIds[i]]
			if exists {
				bookingData[i].Guard.Id = guard.Id
				bookingData[i].Guard.FirstName = guard.FirstName
				bookingData[i].Guard.LastName = guard.LastName
				bookingData[i].Guard.Image = guard.Image
			}
		}
	}

	// Return response based on the bookings fetched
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
