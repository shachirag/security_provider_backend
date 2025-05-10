package commonApis

import (
	"context"
	"math"
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Produce json
// @Success 200 {object} onsiteProtection.GetBookingsPaginationRes
// @Router /customer/bookings/get-pending-bookings [get]
func FetchPendingBookingsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	bookingColl := database.GetCollection("booking")

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":        "pending",
		"paymentStatus": "success",
		"customerId":    customerData.Id,
		"isDeleted":     false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.GetBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := onsiteProtection.BookingsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []onsiteProtection.GetBookingsRes{},
	}

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		var address string
		switch booking.Type {
		case "Onsite Protection":
			if booking.OnSiteLocation != nil {
				address = booking.OnSiteLocation.Site.SiteAddress
			}
		case "Security Ride Share":
			if booking.Location != nil {
				address = booking.Location.PickUp.PickupAddress
			}
		case "Entourage":
			if booking.Entourage != nil {
				if len(booking.Entourage.MoreLocations) > 0 && booking.Entourage.MoreLocations != nil {
					address = booking.Entourage.MoreLocations[0].Address
				}
			}
		default:
			address = "Unknown"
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
		} else if booking.Type == "Entourage" && booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil {
			if booking.Entourage.IsMulitpleDays.Status {
				if booking.Entourage.IsMulitpleDays.FromDate != nil {
					bookingFromDateTime = booking.Entourage.IsMulitpleDays.FromDate
				} else {
					bookingFromDateTime = nil
				}
				if booking.Entourage.IsMulitpleDays.ToDate != nil {
					bookingToDateTime = booking.Entourage.IsMulitpleDays.ToDate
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
		} else if booking.Type == "Entourage" && booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil {
			isMultileDays = &booking.Entourage.IsMulitpleDays.Status
		} else {
			isMultileDays = nil
		}

		appointmentRes := onsiteProtection.GetBookingsRes{
			Id:                  booking.Id,
			Type:                booking.Type,
			GuardType:           booking.GuardType,
			SubType:             booking.SubType,
			BookingDateTime:     bookingDateTime,
			IsMultipleDays:      isMultileDays,
			BookingFromDateTime: bookingFromDateTime,
			BookingToDateTime:   bookingToDateTime,
			TotalAmount:         booking.Price.TotalAmount,
			Status:              booking.Status,
			SiteLocationName:    address,
			DurationInHour:      durationTime,
			DistanceInKm:        distanceInKm,
		}

		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := onsiteProtection.GetBookingsPaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
