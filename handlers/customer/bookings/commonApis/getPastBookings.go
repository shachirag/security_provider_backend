package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"time"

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
	if customerData.Id.IsZero() {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.PastBookingResData{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	filter := bson.M{
		"status": bson.M{
			"$in": []string{"completed", "rejected"},
		},
		"customerId": customerData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(c.Context(), filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
			Status:  false,
			Message: "Failed to fetch past booking data: " + err.Error(),
		})
	}
	defer cursor.Close(c.Context())

	var bookingData []commonApis.GetPastBookingRes
	guardIdMap := make(map[primitive.ObjectID]struct{})

	for cursor.Next(c.Context()) {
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

		var bookingDateTime, bookingFromDateTime, bookingToDateTime *time.Time
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			if booking.OnSiteLocation.IsMulitpleDays.Status {
				if booking.OnSiteLocation.IsMulitpleDays.FromDate != nil {
					bookingFromDateTime = booking.OnSiteLocation.IsMulitpleDays.FromDate
				} else {
					bookingFromDateTime = nil
				}
				if booking.OnSiteLocation.IsMulitpleDays.ToDate != nil {
					bookingToDateTime = booking.OnSiteLocation.IsMulitpleDays.ToDate
				} else {
					bookingToDateTime = nil
				}
			} else {
				if booking.DateTime != nil {
					bookingDateTime = booking.DateTime
				} else {
					bookingDateTime = nil
				}
			}
		} else {
			if booking.DateTime != nil {
				bookingDateTime = booking.DateTime
			} else {
				bookingDateTime = nil
			}
		}

		var isMultileDays *bool
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			isMultileDays = &booking.OnSiteLocation.IsMulitpleDays.Status
		} else {
			isMultileDays = nil
		}
		res := commonApis.GetPastBookingRes{
			Id:                  booking.Id,
			Type:                booking.Type,
			SubType:             booking.SubType,
			IsMultipleDays:      isMultileDays,
			BookingDateTime:     bookingDateTime,
			BookingFromDateTime: bookingFromDateTime,
			BookingToDateTime:   bookingToDateTime,
			TotalAmount:         booking.Price.TotalAmount,
			Status:              booking.Status,
			GuardType:           &booking.GuardType,
			DurationInHour:      &durationTime,
			DistanceInKm:        &distanceInKm,
		}

		if booking.GuardVechileInformation != nil && !booking.GuardVechileInformation.GuardId.IsZero() {
			res.Guard.Id = booking.GuardVechileInformation.GuardId
			guardIdMap[booking.GuardVechileInformation.GuardId] = struct{}{}
		}

		bookingData = append(bookingData, res)
	}

	var guardIds []primitive.ObjectID
	for id := range guardIdMap {
		guardIds = append(guardIds, id)
	}

	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardIds) > 0 {
		guardDetails, err = dataAccess.FetchGuardDetails(ctx, guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.PastBookingResData{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}

		for i := range bookingData {
			guard, exists := guardDetails[bookingData[i].Guard.Id]
			if exists {
				bookingData[i].Guard = commonApis.GuardData{
					Id:        guard.Id,
					FirstName: guard.FirstName,
					LastName:  guard.LastName,
					Image:     guard.Image,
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
