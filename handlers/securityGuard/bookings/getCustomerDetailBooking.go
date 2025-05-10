package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"time"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer by booking
// @Description Fetch customer data by booking
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} guardBookings.BookingGuardResDto
// @Router /guard/bookings/get-customer-data [get]
func FetchCustomerByBooking(c *fiber.Ctx) error {

	var (
		booking      entity.BookingEntity
		customer     entity.CustomerEntity
		bookingColl  = database.GetCollection("booking")
		customerColl = database.GetCollection("customer")
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	err := bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardBookings.BookingGuardResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BookingGuardResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guardFilter := bson.M{
		"_id": guardData.Id,
	}

	var guard entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, guardFilter).Decode(&guard)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BookingGuardResDto{
			Status:  false,
			Message: "Failed to fetch guard from MongoDB: " + err.Error(),
		})
	}

	customerFilter := bson.M{
		"_id": booking.CustomerId,
	}

	err = customerColl.FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BookingGuardResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	adminFilter := bson.M{}

	var admin entity.AdminEntity
	err = database.GetCollection("admin").FindOne(ctx, adminFilter).Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BookingGuardResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var onsiteSiteNeededHours int64
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []guardBookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []guardBookings.OtherLocationsRes
	var polylines []guardBookings.Polylines
	var entouragerageLocation []guardBookings.MoreLocations
	var entourageAllottedHours float64
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			for _, polyLine := range booking.OnSiteLocation.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := guardBookings.Polylines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						polylines = append(polylines, polyline)
					}
				}
			}
		}
		onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
		onsiteSiteNeededHours = booking.OnSiteLocation.NeededHours
		onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
		onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
		onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
	case "Security Ride Share":
		if booking.Location != nil {
			for _, polyLine := range booking.Location.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := guardBookings.Polylines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						polylines = append(polylines, polyline)
					}
				}
			}
		}
		securityRidePickupAddress = booking.Location.PickUp.PickupAddress
		securityRidePickupCoordinates = booking.Location.PickUp.Coordinates
		securityRideDropAddress = booking.Location.Drop.DropAddress
		securityRideDropCoordinates = booking.Location.Drop.Coordinates
	case "Entourage":
		if booking.Entourage != nil {
			for _, polyLine := range booking.Entourage.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := guardBookings.Polylines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						polylines = append(polylines, polyline)
					}
				}
			}
			entouragerageLocation = ConvertEntityMoreLocationsToEntourageOtherLocations(booking.Entourage.MoreLocations)
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.BookingGuardResDto{
			Status:  false,
			Message: "Invalid booking type",
		})
	}

	if booking.Price.Entourage != nil {
		if booking.Price.Entourage.Package != nil {
			entourageAllottedHours = float64(booking.Price.Entourage.Package.AllotedTimeInHrs)
		}

		if booking.Price.Entourage.NonPackage != nil {
			entourageAllottedHours = booking.Price.Entourage.NonPackage.AllotedTimeInHrs
		}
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

	isMainGuard := false
	for _, guard := range booking.GuardVechileInformation.Guards {
		if guard.Role == "leader" && guard.Id == guardData.Id {
			isMainGuard = true
			break
		}
	}

	var assitStatus string
	var totalMinutes int64
	if booking.Assist != nil {
		assitStatus = booking.Assist.Status
		totalMinutes = booking.Assist.TotalMinutes
	}

	var lastTimerStartTime string
	if booking.Assist != nil && len(booking.Assist.Timer) > 0 {
		lastTimerStartTime = booking.Assist.Timer[len(booking.Assist.Timer)-1].StartTime.String()
	}

	var activeEmergency *guardBookings.EmergencyData
	if booking.Emergency != nil && len(*booking.Emergency) > 0 {
		for _, emergency := range *booking.Emergency {
			if emergency.IsAlertActive {
				activeEmergency = &guardBookings.EmergencyData{
					Id:              emergency.Id,
					IsAlertActive:   emergency.IsAlertActive,
					IsAdminClickOk:  emergency.IsAdminClickOk,
					Status:          emergency.Status,
					EmergencyName:   emergency.EmergencyName,
					CurrentLocation: guardBookings.CurrentLocation(emergency.CurrentLocation),
				}
				break
			}
		}
	}

	var bookingTimerMainIsCustomerGivePermissionToEndTrip bool
	var bookingTimerMainStartTime time.Time
	var bookingTimerMainStatus string
	var bookingTimerMainExtraTimeInMinutes int64
	var bookingTimerMainExtraTimeStatus string
	var bookingTimerMainExtraTimePaymemtStatus string
	var bookingTimerMainExtraTimeTotalPriceAfterExtraTime float64
	var extraTimeStartTime time.Time
	var extraTimerEndTime time.Time
	if booking.BookingTimerMain != nil {
		bookingTimerMainIsCustomerGivePermissionToEndTrip = booking.BookingTimerMain.IsCustomerGivePermissionToEndTrip
		bookingTimerMainStartTime = booking.BookingTimerMain.StartTime
		bookingTimerMainStatus = booking.BookingTimerMain.Status
	}

	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		bookingTimerMainExtraTimeInMinutes = booking.BookingTimerMain.ExtraTimer.ExtraTimeInMinutes
		bookingTimerMainExtraTimeStatus = booking.BookingTimerMain.ExtraTimer.Status
		bookingTimerMainExtraTimePaymemtStatus = booking.BookingTimerMain.ExtraTimer.PaymemtStatus
		bookingTimerMainExtraTimeTotalPriceAfterExtraTime = booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
		extraTimeStartTime = booking.BookingTimerMain.ExtraTimer.StartTime
		extraTimerEndTime = booking.BookingTimerMain.ExtraTimer.EndTime
	}

	customerRes := guardBookings.GetCustomerDataByBookingIdRes{
		Id:         booking.Id,
		CustomerId: booking.CustomerId,
		Name:       customer.Name,
		Image:      customer.Image,
		PhoneNumber: guardBookings.PhoneNumber{
			DialCode:    customer.PhoneNumber.DialCode,
			CountryCode: customer.PhoneNumber.CountryCode,
			Number:      customer.PhoneNumber.Number,
		},
		Type: booking.Type,
		SecurityRideShareLocation: &guardBookings.SecurityRideShareLocation{
			PickUp: guardBookings.PickUp{
				PickupAddress: securityRidePickupAddress,
				Type:          "Point",
				Coordinates:   securityRidePickupCoordinates,
			},
			Drop: guardBookings.Drop{
				DropAddress: securityRideDropAddress,
				Type:        "Point",
				Coordinates: securityRideDropCoordinates,
			},
		},
		OnSiteLocation: &guardBookings.OnSiteLocation{
			NeededHours: onsiteSiteNeededHours,
			Site: guardBookings.Site{
				SiteAddress: onsiteSiteAddress,
				Type:        "Point",
				Coordinates: onsiteSiteCoordinates,
			},
			WillGuardLeaveProperty: guardBookings.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
		},
		Entourage: &guardBookings.Entourage{
			MoreLocations: entouragerageLocation,
			AllottedHours: entourageAllottedHours,
		},
		Polylines: polylines,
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
			DialCode:    guard.PhoneNumber.DialCode,
			Number:      guard.PhoneNumber.Number,
			CountryCode: guard.PhoneNumber.CountryCode,
		},
		AdminNumber: guardBookings.PhoneNumber{
			DialCode:    admin.PhoneNumber.DialCode,
			Number:      admin.PhoneNumber.Number,
			CountryCode: admin.PhoneNumber.CountryCode,
		},
		Assist: &guardBookings.AssistData{
			Status:             assitStatus,
			TotalMinutes:       totalMinutes,
			LastTimerStartTime: lastTimerStartTime,
		},
		Emergency:   activeEmergency,
		IsMainGuard: isMainGuard,
		BookingTimerMain: &guardBookings.BookingTimerMain{
			IsCustomerGivePermissionToEndTrip: bookingTimerMainIsCustomerGivePermissionToEndTrip,
			StartTime:                         bookingTimerMainStartTime,
			Status:                            bookingTimerMainStatus,
			ExtraTimer: &guardBookings.ExtraTimer{
				Status:                   bookingTimerMainExtraTimeStatus,
				PaymemtStatus:            bookingTimerMainExtraTimePaymemtStatus,
				ExtraTimeInMinutes:       bookingTimerMainExtraTimeInMinutes,
				TotalPriceAfterExtraTime: bookingTimerMainExtraTimeTotalPriceAfterExtraTime,
				StartTime:                extraTimeStartTime,
				EndTime:                  extraTimerEndTime,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.BookingGuardResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    customerRes,
	})
}

func ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(entityLoc []entity.OtherLocations) []guardBookings.OtherLocationsRes {
	if entityLoc == nil {
		return nil
	}
	onsiteLocs := make([]guardBookings.OtherLocationsRes, len(entityLoc))
	for i, loc := range entityLoc {
		onsiteLocs[i] = guardBookings.OtherLocationsRes{
			Type:        "Point",
			Coordinates: loc.Coordinates,
			Address:     loc.Address,
		}
	}
	return onsiteLocs
}

func ConvertEntityMoreLocationsToEntourageOtherLocations(entityLoc []entity.MoreLocations) []guardBookings.MoreLocations {
	if entityLoc == nil {
		return nil
	}
	entourageLocs := make([]guardBookings.MoreLocations, len(entityLoc))
	for i, loc := range entityLoc {
		entourageLocs[i] = guardBookings.MoreLocations{
			Type:              "Point",
			Coordinates:       loc.Coordinates,
			Address:           loc.Address,
			StayTimeInMinutes: loc.StayTimeInMinutes,
		}
	}
	return entourageLocs
}
