package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch appointments detatl
// @Description Fetch appointments detatl
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "club ID"
// @Produce json
// @Success 200 {object} guardBookings.OnsiteBookingDetailResDto
// @Router /guard/bookings/get-onsite-booking/{id} [get]
func FetchOnsiteBookingById(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	guardrData := middleware.GetMiddlewareData(c)

	idParam := c.Params("id")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardBookings.OnsiteBookingDetailResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var vehicleInfo []guardBookings.VehicleDetails
	var guardInfo []guardBookings.GuardDetails
	guardId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		var leaderGuards []guardBookings.GuardDetails
		var otherGuards []guardBookings.GuardDetails

		for _, guard := range booking.GuardVechileInformation.Guards {
			guardDetails := guardBookings.GuardDetails{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Role:      guard.Role,
			}

			if guard.Role == "leader" {
				leaderGuards = append(leaderGuards, guardDetails)
				guardId = guard.Id
			} else {
				otherGuards = append(otherGuards, guardDetails)
			}
		}

		guardInfo = append(leaderGuards, otherGuards...)

		var mainVehicle []guardBookings.VehicleDetails
		var otherVehicles []guardBookings.VehicleDetails

		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			vehicleDetails := guardBookings.VehicleDetails{
				Id:        vehicle.Id,
				Name:      vehicle.Name,
				Role:      vehicle.Role,
				CarNumber: vehicle.AssetNumber,
				Image:     vehicle.Image,
			}

			if vehicle.Role == "main" {
				mainVehicle = append(mainVehicle, vehicleDetails)
			} else {
				otherVehicles = append(otherVehicles, vehicleDetails)
			}
		}

		vehicleInfo = append(mainVehicle, otherVehicles...)
	}

	adminFilter := bson.M{}

	var admin entity.AdminEntity
	err = database.GetCollection("admin").FindOne(ctx, adminFilter).Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	var guardData entity.SecurityGuardEntity
	guardFilter := bson.M{
		"_id": guardrData.Id,
	}
	err = database.GetCollection("securityGuard").FindOne(ctx, guardFilter).Decode(&guardData)
	if err != nil {
		return c.Status(500).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the guard: " + err.Error(),
		})
	}

	var customer entity.CustomerEntity
	customerFilter := bson.M{
		"_id": booking.CustomerId,
	}
	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return c.Status(500).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the customer: " + err.Error(),
		})
	}

	var review entity.CustomerReviewEntity
	reviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"guardId":    guardId,
		"bookingId":  bookingObjIdID,
	}
	err = database.GetCollection("customerReview").FindOne(ctx, reviewFilter).Decode(&review)
	var reviewRes *guardBookings.Review
	if err != nil {
		if err == mongo.ErrNoDocuments {
			reviewRes = nil
		} else {
			return c.Status(500).JSON(guardBookings.SecurityRideShareBookingDetailResDto{
				Status:  false,
				Message: "Internal server error, while getting the review: " + err.Error(),
			})
		}
	} else {
		reviewRes = &guardBookings.Review{
			Id:          review.Id,
			Rating:      review.Rating,
			Description: review.Description,
		}
	}

	var cancelReason string
	if booking.CancelBy != nil {
		cancelReason = booking.CancelBy.Reason
	}

	var onsiteSiteAddress string
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []guardBookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionBookingsOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []guardBookings.OtherLocationsRes
	if booking.OnSiteLocation != nil {
		onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
		onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
		onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
		onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
	}

	var durationInHour int64
	if booking.Price.DurationPrice != nil {
		durationInHour = booking.Price.DurationPrice.DurationInHour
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

	bookingRes := guardBookings.GetOnsiteBookingDetailResDto{
		Id:             booking.Id,
		Type:           booking.Type,
		GuardType:      booking.GuardType,
		TotalAmount:    booking.Price.TotalAmount,
		DurationInHour: durationInHour,
		BookingId:      booking.BookingId,
		Customer: guardBookings.CustomerData{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
			PhoneNumber: guardBookings.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
		},
		VehicleDetails: vehicleInfo,
		GuardDetails:   guardInfo,
		OnSiteLocation: &guardBookings.OnSiteLocation{
			Site: guardBookings.Site{
				SiteAddress: onsiteSiteAddress,
				Coordinates: onsiteSiteCoordinates,
				Type:        "Point",
			},
			WillGuardLeaveProperty: guardBookings.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
		},
		Review:       reviewRes,
		CancelReason: &cancelReason,
		StreamChannelIds: &guardBookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: guardBookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts: adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts: guardUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: guardBookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: guardBookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		GuardPhoneNumber: guardBookings.PhoneNumber{
			DialCode:    guardData.PhoneNumber.DialCode,
			Number:      guardData.PhoneNumber.Number,
			CountryCode: guardData.PhoneNumber.CountryCode,
		},
		AdminNumber: guardBookings.PhoneNumber{
			DialCode:    admin.PhoneNumber.DialCode,
			Number:      admin.PhoneNumber.Number,
			CountryCode: admin.PhoneNumber.CountryCode,
		},
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.OnsiteBookingDetailResDto{
		Status:  true,
		Message: "Booking Detail Fetched Successfully",
		Data:    bookingRes,
	})
}

func ConvertEntityOtherLocationsToOnsiteProtectionBookingsOtherLocations(entityLoc []entity.OtherLocations) []guardBookings.OtherLocationsRes {
	if entityLoc == nil {
		return nil
	}
	onsiteLocs := make([]guardBookings.OtherLocationsRes, len(entityLoc))
	for i, loc := range entityLoc {
		onsiteLocs[i] = guardBookings.OtherLocationsRes{
			Address:     loc.Address,
			Type:        "Point",
			Coordinates: loc.Coordinates,
		}
	}
	return onsiteLocs
}
