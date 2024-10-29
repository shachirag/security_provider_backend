package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"time"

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
		"bookingId":  bookingObjIdID,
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
		"bookingId":  bookingObjIdID,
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
	cancelBy := ""
	var cancelTime time.Time
	if booking.CancelBy != nil {
		cancelReason = booking.CancelBy.Reason
		cancelTime = booking.CancelBy.CancelOn
		cancelBy = booking.CancelBy.Type
	}

	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []bookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []bookings.OtherLocationsRes
	var onsitePolylines []bookings.PolyLines
	var securityRidePolylines []bookings.PolyLines
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
			onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
			onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
			onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
			if booking.OnSiteLocation != nil {
				for _, polyLine := range booking.OnSiteLocation.PolyLines {
					if polyLine.Status {
						for _, line := range polyLine.PolyLine {
							polyline := bookings.PolyLines{
								Lat: line.Lat,
								Lng: line.Lng,
							}
							onsitePolylines = append(onsitePolylines, polyline)
						}
					}
				}
			}
		}
	case "Security Ride Share":
		if booking.Location != nil {
			securityRidePickupAddress = booking.Location.PickUp.PickupAddress
			securityRidePickupCoordinates = booking.Location.PickUp.Coordinates
			securityRideDropAddress = booking.Location.Drop.DropAddress
			securityRideDropCoordinates = booking.Location.Drop.Coordinates
			if booking.Location != nil {
				for _, polyLine := range booking.Location.PolyLines {
					if polyLine.Status {
						for _, line := range polyLine.PolyLine {
							polyline := bookings.PolyLines{
								Lat: line.Lat,
								Lng: line.Lng,
							}
							securityRidePolylines = append(securityRidePolylines, polyline)
						}
					}
				}
			}
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Invalid Booking Type",
		})
	}

	var durationTime int64
	if booking.Price.DurationPrice != nil {
		durationTime = booking.Price.DurationPrice.DurationInHour
	}

	var adminLocationUnreadCounts int32
	if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
		adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
	}

	customerAdminChannelId := ""
	guardAdminChannelId := ""
	customerGuardChannelId := ""
	var adminUnreadCountsInGuardAdminChannel int64
	var adminLocationUnreadCountsInGuardAdminChannel int64
	var adminUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerGuardChannel int64
	var guardUnreadCountsInGuardAdminChannel int64
	var guardUnreadCountsInCustomerGuardChannel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		adminLocationUnreadCountsInGuardAdminChannel = int64(adminLocationUnreadCounts)
		adminUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.AdminUnreadCounts
		adminUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.AdminUnreadCounts
		customerUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.CustomerUnreadCounts
		customerUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.CustomerUnreadCounts
		guardUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.GuardUnreadCounts
		guardUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.GuardUnreadCounts
	}

	var fromDate time.Time
	var toDate time.Time
	var dateTime time.Time

	if booking.OnSiteLocation != nil && booking.OnSiteLocation.IsMulitpleDays.FromDate != nil {
		fromDate = *booking.OnSiteLocation.IsMulitpleDays.FromDate
	}

	if booking.OnSiteLocation != nil && booking.OnSiteLocation.IsMulitpleDays.ToDate != nil {
		toDate = *booking.OnSiteLocation.IsMulitpleDays.ToDate
	}

	if booking.OnSiteLocation != nil && booking.DateTime != nil {
		dateTime = *booking.DateTime
	}

	bookingRes := bookings.GetBookingDetailResDto{
		Id:              booking.Id,
		Type:            booking.Type,
		GuardType:       booking.GuardType,
		TotalAmount:     booking.Price.TotalAmount,
		SubType:         booking.SubType,
		BookingDateTime: booking.DateTime,
		Purpose:         booking.Reason,
		SecurityGuard: &bookings.SecurityGuardDetails{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Email:     guard.Email,
			Image:     guard.Image,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    guard.PhoneNumber.DialCode,
				CountryCode: guard.PhoneNumber.CountryCode,
				Number:      guard.PhoneNumber.Number,
			},
		},
		GuardLastLocationUpdatedTime: booking.GuardLastLocationUpdatedTime,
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
			CarNumber: vehicle.Car.AssetNumber,
		},
		CustomerFeedback: &bookings.Feedback{
			Rating:      guardReview.Rating,
			Description: guardReview.Description,
		},
		GuardFeedback: &bookings.Feedback{
			Rating:      customerReview.Rating,
			Description: customerReview.Description,
		},
		SecurityRideShareLocation: &bookings.SecurityRideShareLocation{
			PickUp: bookings.PickUp{
				PickupAddress: securityRidePickupAddress,
				Type:          "Point",
				Coordinates:   securityRidePickupCoordinates,
			},
			Drop: bookings.Drop{
				DropAddress: securityRideDropAddress,
				Type:        "Point",
				Coordinates: securityRideDropCoordinates,
			},
			Polylines: securityRidePolylines,
		},
		OnSiteLocation: &bookings.OnSiteLocation{
			DressCode: bookings.DressCode{
				Name:  booking.OnSiteLocation.DressCode.Name,
				Image: booking.OnSiteLocation.DressCode.Image,
			},
			NoOfGuards:   booking.OnSiteLocation.NoOfGuards,
			NoOfVehicles: booking.OnSiteLocation.NoOfVehicles,
			BusinessInformation: bookings.BusinessInformation{
				Name:  booking.OnSiteLocation.BusinessInformation.Name,
				Email: booking.OnSiteLocation.BusinessInformation.Email,
				PhoneNumber: bookings.PhoneNumber{
					DialCode:    booking.OnSiteLocation.BusinessInformation.PhoneNumber.DialCode,
					Number:      booking.OnSiteLocation.BusinessInformation.PhoneNumber.Number,
					CountryCode: booking.OnSiteLocation.BusinessInformation.PhoneNumber.CountryCode,
				},
				Business: bookings.BusinessBookingDto{
					Type:  booking.OnSiteLocation.BusinessInformation.Business.Name,
					Price: booking.OnSiteLocation.BusinessInformation.Business.Price,
				},
			},
			GuardsRoleAndResponsiblities: booking.OnSiteLocation.GuardsRoleAndResponsiblities,
			NeededHours:                  booking.OnSiteLocation.NeededHours,
			WillNeedPatrolServices:       booking.OnSiteLocation.WillNeedPatrolServices,
			IsMulitpleDays: bookings.IsMulitpleDays{
				Status:   booking.OnSiteLocation.IsMulitpleDays.Status,
				FromDate: &fromDate,
				ToDate:   &toDate,
				DateTime: &dateTime,
			},
			Site: bookings.SiteAddress{
				SiteAddress: onsiteSiteAddress,
				Type:        "Point",
				Coordinates: onsiteSiteCoordinates,
			},
			WillGuardLeaveProperty: bookings.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
			Polylines: onsitePolylines,
		},
		CancelBy:                               &cancelBy,
		CancelReason:                           &cancelReason,
		CancelOn:                               &cancelTime,
		RequiredHour:                           &durationTime,
		RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
		Heading:                                booking.Heading,
		GuardCurrentLocation:                   (*bookings.GuardCurrentLocation)(booking.GuardCurrentLocation),
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
		StreamChannelIds: &bookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: bookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts:         adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts:         guardUnreadCountsInGuardAdminChannel,
			AdminLocationUnreadCounts: adminLocationUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		OngoingStatus: booking.OngoingStatus,
		Status:        booking.Status,
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingDetailResDto{
		Status:   true,
		Message:  "Booking Detail Fetched Successfully",
		Customer: bookingRes,
	})
}

func ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(entityLoc []entity.OtherLocations) []bookings.OtherLocationsRes {
	if entityLoc == nil {
		return nil
	}
	onsiteLocs := make([]bookings.OtherLocationsRes, len(entityLoc))
	for i, loc := range entityLoc {
		onsiteLocs[i] = bookings.OtherLocationsRes{
			Type:        "Point",
			Coordinates: loc.Coordinates,
			Address:     loc.Address,
		}
	}
	return onsiteLocs
}

func ConvertEntityPolylinesToOnsiteProtectionPolylines(entityPolylines *[]entity.GuardLocationToPickupLocationPolylines) *[]bookings.GuardLocationToPickupLocationPolylines {
	if entityPolylines == nil {
		return nil
	}
	var polylines []bookings.GuardLocationToPickupLocationPolylines
	for _, polyline := range *entityPolylines {
		polylines = append(polylines, bookings.GuardLocationToPickupLocationPolylines{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}
	return &polylines
}
