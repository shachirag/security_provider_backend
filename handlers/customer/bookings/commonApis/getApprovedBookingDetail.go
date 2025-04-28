package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	middleware "security_provider_backend/dto/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch appointments detatl
// @Description Fetch appointments detatl
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "club ID"
// @Produce json
// @Success 200 {object} onsiteProtection.BookingDetailResDto
// @Router /customer/bookings/get-approved-booking-detail/{id} [get]
func FetchBookingById(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Params("id")

	customerData := middleware.GetMiddlewareData(c)

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.BookingDetailResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	customerFilter := bson.M{
		"_id": customerData.Id,
	}
	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	var vehicleInfo []onsiteProtection.Vehicle
	var guardInfo []onsiteProtection.SecurityGuardDetails
	guardId := primitive.ObjectID{}

	if booking.GuardVechileInformation != nil {
		var leaderGuards []onsiteProtection.SecurityGuardDetails
		var otherGuards []onsiteProtection.SecurityGuardDetails

		for _, guard := range booking.GuardVechileInformation.Guards {
			guardDetails := onsiteProtection.SecurityGuardDetails{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Role:      guard.Role,
				PhoneNumber: onsiteProtection.PhoneNumber{
					DialCode:    guard.PhoneNumber.DialCode,
					Number:      guard.PhoneNumber.Number,
					CountryCode: guard.PhoneNumber.CountryCode,
				},
			}

			if guard.Role == "leader" {
				leaderGuards = append(leaderGuards, guardDetails)
				guardId = guard.Id
			} else {
				otherGuards = append(otherGuards, guardDetails)
			}
		}

		guardInfo = append(leaderGuards, otherGuards...)

		var mainVehicle []onsiteProtection.Vehicle
		var otherVehicles []onsiteProtection.Vehicle

		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			vehicleDetails := onsiteProtection.Vehicle{
				Id:          vehicle.Id,
				AssetNumber: vehicle.AssetNumber,
				Role:        vehicle.Role,
				Image:       vehicle.Image,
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
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	var mainGuard entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": mainGuard}).Decode(&mainGuard)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch securityGuard from MongoDB: " + err.Error(),
		})
	}

	var review entity.CustomerReviewEntity
	reviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"guardId":    guardId,
		"bookingId":  bookingObjIdID,
	}
	err = database.GetCollection("guardReview").FindOne(ctx, reviewFilter).Decode(&review)
	var reviewRes *onsiteProtection.Review
	if err != nil {
		if err == mongo.ErrNoDocuments {
			reviewRes = nil
		} else {
			return c.Status(500).JSON(onsiteProtection.BookingDetailResDto{
				Status:  false,
				Message: "Internal server error, while getting the review: " + err.Error(),
			})
		}
	} else {
		reviewRes = &onsiteProtection.Review{
			Id:          review.Id,
			Rating:      review.Rating,
			Description: review.Description,
		}
	}

	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []onsiteProtection.OtherLocationsRes
	var entourageLocation []onsiteProtection.MoreLocations
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []onsiteProtection.OtherLocationsRes
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
			onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
			onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
			onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
		}
	case "Security Ride Share":
		if booking.Location != nil {
			securityRidePickupAddress = booking.Location.PickUp.PickupAddress
			securityRidePickupCoordinates = booking.Location.PickUp.Coordinates
			securityRideDropAddress = booking.Location.Drop.DropAddress
			securityRideDropCoordinates = booking.Location.Drop.Coordinates
		}
	case "Entourage":
		if booking.Entourage != nil {
			entourageLocation = ConvertEntityMoreLocationsToEntourageOtherLocations(booking.Entourage.MoreLocations)
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingDetailResDto{
			Status:  false,
			Message: "Invalid Booking Type",
		})
	}

	var cancelReason string
	if booking.CancelBy != nil {
		cancelReason = booking.CancelBy.Reason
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

	bookingRes := onsiteProtection.GetBookingDetailResDto{
		Id:            booking.Id,
		Type:          booking.Type,
		GuardType:     booking.GuardType,
		TotalAmount:   booking.Price.TotalAmount,
		SecurityGuard: guardInfo,
		Vehicle:       vehicleInfo,
		SubType:       booking.SubType,
		SecurityRideShareLocation: &onsiteProtection.SecurityRideShareLocation{
			PickUp: onsiteProtection.PickUp{
				PickupAddress: securityRidePickupAddress,
				Type:          "Point",
				Coordinates:   securityRidePickupCoordinates,
			},
			Drop: onsiteProtection.Drop{
				DropAddress: securityRideDropAddress,
				Type:        "Point",
				Coordinates: securityRideDropCoordinates,
			},
		},
		CancelReason: &cancelReason,
		GuardMobileNumber: onsiteProtection.PhoneNumber{
			DialCode:    mainGuard.PhoneNumber.DialCode,
			Number:      mainGuard.PhoneNumber.Number,
			CountryCode: mainGuard.PhoneNumber.CountryCode,
		},
		OnSiteLocation: &onsiteProtection.OnSiteLocation{
			Site: onsiteProtection.SiteAddress{
				SiteAddress: onsiteSiteAddress,
				Type:        "Point",
				Coordinates: onsiteSiteCoordinates,
			},
			WillGuardLeaveProperty: onsiteProtection.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
		},
		Entourage: &onsiteProtection.Entourage{
			MoreLocations: entourageLocation,
		},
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
		Review: reviewRes,
		CustomerPhoneNumber: onsiteProtection.PhoneNumber{
			DialCode:    customer.PhoneNumber.DialCode,
			Number:      customer.PhoneNumber.Number,
			CountryCode: customer.PhoneNumber.CountryCode,
		},
		AdminDetails: onsiteProtection.AdminDetails{
			FirstName: admin.FirstName,
			LastName:  admin.LastName,
			Email:     admin.Email,
			Image:     admin.Image,
			PhoneNumber: onsiteProtection.PhoneNumber{
				DialCode:    admin.PhoneNumber.DialCode,
				Number:      admin.PhoneNumber.Number,
				CountryCode: admin.PhoneNumber.CountryCode,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.BookingDetailResDto{
		Status:   true,
		Message:  "Booking Detail Fetched Successfully",
		Customer: bookingRes,
	})
}

func ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(entityLoc []entity.OtherLocations) []onsiteProtection.OtherLocationsRes {
	if entityLoc == nil {
		return nil
	}
	onsiteLocs := make([]onsiteProtection.OtherLocationsRes, len(entityLoc))
	for i, loc := range entityLoc {
		onsiteLocs[i] = onsiteProtection.OtherLocationsRes{
			Type:        "Point",
			Coordinates: loc.Coordinates,
			Address:     loc.Address,
		}
	}
	return onsiteLocs
}

func ConvertEntityMoreLocationsToEntourageOtherLocations(entityLoc []entity.MoreLocations) []onsiteProtection.MoreLocations {
	if entityLoc == nil {
		return nil
	}
	entourageLocs := make([]onsiteProtection.MoreLocations, len(entityLoc))
	for i, loc := range entityLoc {
		entourageLocs[i] = onsiteProtection.MoreLocations{
			Type:              "Point",
			Coordinates:       loc.Coordinates,
			Address:           loc.Address,
			StayTimeInMinutes: loc.StayTimeInMinutes,
		}
	}
	return entourageLocs
}
