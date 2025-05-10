package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	middleware "security_provider_backend/dto/middleware"
	"time"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch guard data By ID
// @Description Fetch guard data By ID
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} onsiteProtection.BookingCustomerResDto
// @Router /customer/bookings/get-guard-data [get]
func FetchGuardByBooking(c *fiber.Ctx) error {

	var (
		booking     entity.BookingEntity
		bookingColl = database.GetCollection("booking")
	)

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":     "ongoing",
		"customerId": customerData.Id,
		"isDeleted":  false,
	}

	err := bookingColl.FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.BookingCustomerResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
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
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	var leaderGuard *entity.Guards
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guard.Role == "leader" {
				leaderGuard = &guard
				break
			}
		}
	}

	var mainVehicle *entity.Vehicles
	if booking.GuardVechileInformation != nil {
		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			if vehicle.Role == "main" {
				mainVehicle = &vehicle
				break
			}
		}
	}

	adminFilter := bson.M{}

	var admin entity.AdminEntity
	err = database.GetCollection("admin").FindOne(ctx, adminFilter).Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var onsiteSiteNeedeHours int64
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []onsiteProtection.OtherLocationsRes
	var entouragerageLocation []onsiteProtection.MoreLocations
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []onsiteProtection.OtherLocationsRes
	var polylines []onsiteProtection.Polylines
	var entourageAllottedHours float64
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			for _, polyLine := range booking.OnSiteLocation.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := onsiteProtection.Polylines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						polylines = append(polylines, polyline)
					}
				}
			}
		}
		onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
		onsiteSiteNeedeHours = booking.OnSiteLocation.NeededHours
		onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
		onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
		onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
	case "Security Ride Share":
		if booking.Location != nil {
			for _, polyLine := range booking.Location.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := onsiteProtection.Polylines{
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
						polyline := onsiteProtection.Polylines{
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
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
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
	var customerUnreadCountsInCustomerAdminCahnnel int64
	var customerUnreadCountsInCustomerGuardCahnnel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		customerUnreadCountsInCustomerAdminCahnnel = booking.StreamChannelIds.CustomerAdminChannel.CustomerUnreadCounts
		customerUnreadCountsInCustomerGuardCahnnel = booking.StreamChannelIds.CustomerGuardChannel.CustomerUnreadCounts
	}

	var assitStatus string
	var paymentStatus string
	var totalMinutes int64
	var assistTimerCost float64
	if booking.Assist != nil {
		assitStatus = booking.Assist.Status
		paymentStatus = booking.Assist.PaymentStatus
		totalMinutes = booking.Assist.TotalMinutes
		assistTimerCost = booking.Assist.TotalCost
	}

	var bookingTimerMainIsCustomerGivePermissionToEndTrip bool
	var bookingTimerMainStartTime time.Time
	var bookingTimerMainStatus string
	var bookingTimerMainExtraTimeInMinutes int64
	var bookingTimerMainExtraTimeStatus string
	var bookingTimerMainExtraTimePaymemtStatus string
	var extraTimeStartTime time.Time
	var extraTimerEndTime time.Time
	var bookingTimerMainExtraTimeTotalPriceAfterExtraTime float64
	if booking.BookingTimerMain != nil {
		bookingTimerMainIsCustomerGivePermissionToEndTrip = booking.BookingTimerMain.IsCustomerGivePermissionToEndTrip
		bookingTimerMainStartTime = booking.BookingTimerMain.StartTime
		bookingTimerMainStatus = booking.BookingTimerMain.Status
	}

	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		bookingTimerMainExtraTimeInMinutes = booking.BookingTimerMain.ExtraTimer.ExtraTimeInMinutes
		bookingTimerMainExtraTimeStatus = booking.BookingTimerMain.ExtraTimer.Status
		bookingTimerMainExtraTimePaymemtStatus = booking.BookingTimerMain.ExtraTimer.PaymemtStatus
		// bookingTimerMainExtraTimeTotalPriceAfterExtraTime = booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
		extraTimeStartTime = booking.BookingTimerMain.ExtraTimer.StartTime
		extraTimerEndTime = booking.BookingTimerMain.ExtraTimer.EndTime
		bookingTimerMainExtraTimeTotalPriceAfterExtraTime = booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
	}

	var lastTimerStartTime string
	if booking.Assist != nil && len(booking.Assist.Timer) > 0 {
		lastTimerStartTime = booking.Assist.Timer[len(booking.Assist.Timer)-1].StartTime.String()
	}

	var leaderGuardCurrentLocation *onsiteProtection.GuardCurrentLocation
	if booking.GuardCurrentLocation != nil {
		for _, guard := range *booking.GuardCurrentLocation {
			if guard.GuardRole == "leader" {
				leaderGuardCurrentLocation = &onsiteProtection.GuardCurrentLocation{
					GuardId:                      guard.GuardId,
					Coordinates:                  guard.Coordinates,
					GuardLastLocationUpdatedTime: guard.GuardLastLocationUpdatedTime,
					GuardRole:                    guard.GuardRole,
					Type:                         guard.Type,
					RemainingDistanceInKm:        guard.RemainingDistanceInKm,
					Heading:                      guard.Heading,
				}
				break
			}
		}
	}

	guardVehicleRes := onsiteProtection.GetGuardDataByBookingRes{
		Id: booking.Id,
		GuardInformation: onsiteProtection.GuardInformation{
			Id:        leaderGuard.Id,
			FirstName: leaderGuard.FirstName,
			LastName:  leaderGuard.LastName,
			Image:     leaderGuard.Image,
			PhoneNumber: onsiteProtection.PhoneNumber{
				DialCode:    leaderGuard.PhoneNumber.DialCode,
				CountryCode: leaderGuard.PhoneNumber.CountryCode,
				Number:      leaderGuard.PhoneNumber.Number,
			},
		},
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
		Entourage: &onsiteProtection.Entourage{
			MoreLocations:    entouragerageLocation,
			AllotedTimeInHrs: entourageAllottedHours,
		},
		OnSiteLocation: &onsiteProtection.OnSiteLocation{
			NeededHours: onsiteSiteNeedeHours,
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
		Type: booking.Type,
		VehicleInformation: onsiteProtection.VehicleInformation{
			Id:        mainVehicle.Id,
			Image:     mainVehicle.Image,
			CarNumber: mainVehicle.AssetNumber,
			Role:      mainVehicle.Role,
		},
		Polylines: polylines,
		Otp:       booking.Otp,
		// RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
		// Heading:                                booking.Heading,
		GuardCurrentLocation:                   leaderGuardCurrentLocation,
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
		StreamChannelIds: &onsiteProtection.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		CustomerAdminChannelUnreadCounts: onsiteProtection.CustomerAdminChannelUnreadCounts{
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminCahnnel,
		},
		CustomerGuardChannelUnreadCounts: onsiteProtection.CustomerGuardChannelUnreadCounts{
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardCahnnel,
		},
		CustomerPhoneNumber: onsiteProtection.PhoneNumber{
			DialCode:    customer.PhoneNumber.DialCode,
			Number:      customer.PhoneNumber.Number,
			CountryCode: customer.PhoneNumber.CountryCode,
		},
		AdminNumber: onsiteProtection.PhoneNumber{
			DialCode:    admin.PhoneNumber.DialCode,
			Number:      admin.PhoneNumber.Number,
			CountryCode: admin.PhoneNumber.CountryCode,
		},
		Assist: &onsiteProtection.AssistData{
			Status:             assitStatus,
			TotalMinutes:       totalMinutes,
			PaymentStatus:      paymentStatus,
			LastTimerStartTime: lastTimerStartTime,
			TotalCost:          assistTimerCost,
		},
		BookingTimerMain: &onsiteProtection.BookingTimerMain{
			IsCustomerGivePermissionToEndTrip: bookingTimerMainIsCustomerGivePermissionToEndTrip,
			StartTime:                         bookingTimerMainStartTime,
			Status:                            bookingTimerMainStatus,
			ExtraTimer: &onsiteProtection.ExtraTimer{
				Status:                   bookingTimerMainExtraTimeStatus,
				PaymemtStatus:            bookingTimerMainExtraTimePaymemtStatus,
				StartTime:                extraTimeStartTime,
				EndTime:                  extraTimerEndTime,
				ExtraTimeInMinutes:       bookingTimerMainExtraTimeInMinutes,
				TotalPriceAfterExtraTime: bookingTimerMainExtraTimeTotalPriceAfterExtraTime,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.BookingCustomerResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    guardVehicleRes,
	})
}

func ConvertEntityPolylinesToOnsiteProtectionPolylines(entityPolylines *[]entity.GuardLocationToPickupLocationPolylines) *[]onsiteProtection.GuardLocationToPickupLocationPolylines {
	if entityPolylines == nil {
		return nil
	}
	var polylines []onsiteProtection.GuardLocationToPickupLocationPolylines
	for _, polyline := range *entityPolylines {
		if polyline.GuardRole == "leader" {
			for _, polyline := range polyline.Polylines {
				polylines = append(polylines, onsiteProtection.GuardLocationToPickupLocationPolylines{
					Lat: polyline.Lat,
					Lng: polyline.Lng,
				})
			}
		}
	}
	return &polylines
}
