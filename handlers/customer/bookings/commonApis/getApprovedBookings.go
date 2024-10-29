package commonApis

import (
	"math"
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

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
// @Success 200 {object} onsiteProtection.GetApprovedBookingsPaginationRes
// @Router /customer/bookings/get-approved-bookings [get]
func FetchApprovedBookingsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	bookingColl := database.GetCollection("booking")

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":     "approved",
		"customerId": customerData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := onsiteProtection.ApprovedPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []onsiteProtection.GetApprovedBookingsRes{},
	}

	guardIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
		}

		var durationTime int64
		if booking.Price.DurationPrice != nil {
			durationTime = booking.Price.DurationPrice.DurationInHour
		}

		var distanceInKm float64
		if booking.Price.DistancePrice != nil {
			distanceInKm = booking.Price.DistancePrice.DistanceInKm
		}

		customerAdminChannelId := ""
		guardAdminChannelId := ""
		customerGuardChannelId := ""
		var adminUnreadCountsInGuardAdminChannel int64
		var adminUnreadCountsInCustomerAdminChannel int64
		var customerUnreadCountsInCustomerAdminChannel int64
		var customerUnreadCountsInCustomerGuardChannel int64
		var guardUnreadCountsInGuardAdminChannel int64
		var guardUnreadCountsInCustomerGuardChannel int64
		if booking.StreamChannelIds != nil {
			customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
			guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
			customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
			adminUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.AdminUnreadCounts
			adminUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.AdminUnreadCounts
			customerUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.CustomerUnreadCounts
			customerUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.CustomerUnreadCounts
			guardUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.GuardUnreadCounts
			guardUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.GuardUnreadCounts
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

		appointmentRes := onsiteProtection.GetApprovedBookingsRes{
			Id:                  booking.Id,
			Type:                booking.Type,
			GuardType:           booking.GuardType,
			BookingDateTime:     bookingDateTime,
			IsMultipleDays:      isMultileDays,
			BookingFromDateTime: bookingFromDateTime,
			BookingToDateTime:   bookingToDateTime,
			TotalAmount:         booking.Price.TotalAmount,
			Status:              booking.Status,
			SubType:             booking.SubType,
			DurationInHour:      &durationTime,
			DistanceInKm:        distanceInKm,
			StreamChannelIds: &onsiteProtection.StreamChannelIds{
				CustomerAdminChannelId: customerAdminChannelId,
				GuardAdminChannelId:    guardAdminChannelId,
				CustomerGuardChannelId: customerGuardChannelId,
			},
			GuardAdminChannelUnreadCounts: onsiteProtection.GuardAdminChannelUnreadCounts{
				AdminUnreadCounts: adminUnreadCountsInGuardAdminChannel,
				GuardUnreadCounts: guardUnreadCountsInGuardAdminChannel,
			},
			CustomerAdminChannelUnreadCounts: onsiteProtection.CustomerAdminChannelUnreadCounts{
				AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
				CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
			},
			CustomerGuardChannelUnreadCounts: onsiteProtection.CustomerGuardChannelUnreadCounts{
				GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
				CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
			},
		}

		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	// Check if guardIds slice is empty or not before proceeding
	if len(guardIds) > 0 {
		guardDetails := map[primitive.ObjectID]entity.SecurityGuardEntity{}
		guardFilter := bson.M{"_id": bson.M{"$in": guardIds}}
		guardCur, err := database.GetCollection("securityGuard").Find(ctx, guardFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}
		defer guardCur.Close(ctx)

		for guardCur.Next(ctx) {
			var guard entity.SecurityGuardEntity
			err := guardCur.Decode(&guard)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
					Status:  false,
					Message: "Failed to decode guard data: " + err.Error(),
				})
			}
			guardDetails[guard.Id] = guard
		}

		for i := 0; i < len(response.BookingsRes); i++ {
			if i < len(guardIds) {
				guard, exists := guardDetails[guardIds[i]]
				if exists {
					response.BookingsRes[i].SecurityGuard.Id = guard.Id
					response.BookingsRes[i].SecurityGuard.FirstName = guard.FirstName
					response.BookingsRes[i].SecurityGuard.LastName = guard.LastName
					response.BookingsRes[i].SecurityGuard.Image = guard.Image
				}
			}
		}
	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetApprovedBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := onsiteProtection.GetApprovedBookingsPaginationRes{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
