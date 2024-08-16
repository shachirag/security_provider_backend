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
		booking           entity.BookingEntity
		bookingColl       = database.GetCollection("booking")
		securityGuardColl = database.GetCollection("securityGuard")
		vehicleColl       = database.GetCollection("vehicle")
	)

	customerData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":     "ongoing",
		"customerId": customerData.Id,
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

	var guard entity.SecurityGuardEntity
	if booking.GuardVechileInformation != nil {
		guardFilter := bson.M{
			"_id": booking.GuardVechileInformation.GuardId,
		}
		err = securityGuardColl.FindOne(ctx, guardFilter).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
				Status:  false,
				Message: "Failed to fetch guard from MongoDB: " + err.Error(),
			})
		}
	}

	var vehicle entity.VehicleEntity
	if booking.GuardVechileInformation != nil {
		vehicleFilter := bson.M{
			"_id": booking.GuardVechileInformation.VehicleId,
		}
		err = vehicleColl.FindOne(ctx, vehicleFilter).Decode(&vehicle)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
				Status:  false,
				Message: "Failed to fetch vehicle from MongoDB: " + err.Error(),
			})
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
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []onsiteProtection.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []onsiteProtection.OtherLocationsRes
	var polylines []onsiteProtection.Polylines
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
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
			Status:  false,
			Message: "Invalid booking type",
		})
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

	var totalMinutes int64
	if booking.Assist != nil {
		totalMinutes = booking.Assist.TotalMinutes
		if len(booking.Assist.Timer) > 0 {
			lastTimer := booking.Assist.Timer[len(booking.Assist.Timer)-1]
			if lastTimer.EndTime == nil {
				currentTime := time.Now().UTC()
				duration := currentTime.Sub(lastTimer.StartTime)
				minutes := duration.Minutes()
				if minutes < 1 {
					if duration.Seconds() < 30 {
						totalMinutes += int64(minutes)
					} else {
						totalMinutes += int64(minutes) + 1
					}
				} else {
					totalMinutes += int64(minutes)
				}
			}
		}
	}

	var assitStatus string
	var paymentStatus string
	if booking.Assist != nil {
		assitStatus = booking.Assist.Status
		paymentStatus = booking.Assist.PaymentStatus
	}

	guardVehicleRes := onsiteProtection.GetGuardDataByBookingRes{
		Id: booking.Id,
		GuardInformation: onsiteProtection.GuardInformation{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Image:     guard.Image,
			PhoneNumber: onsiteProtection.PhoneNumber{
				DialCode:    guard.PhoneNumber.DialCode,
				CountryCode: guard.PhoneNumber.CountryCode,
				Number:      guard.PhoneNumber.Number,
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
		Type: booking.Type,
		VehicleInformation: onsiteProtection.VehicleInformation{
			Id:        vehicle.Id,
			Image:     vehicle.Car.Image,
			CarNumber: vehicle.Car.CarNumber,
		},
		Polylines:                              polylines,
		Otp:                                    booking.Otp,
		RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
		Heading:                                booking.Heading,
		GuardCurrentLocation:                   (*onsiteProtection.GuardCurrentLocation)(booking.GuardCurrentLocation),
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
			Status:        assitStatus,
			TotalMinutes:  totalMinutes,
			PaymentStatus: paymentStatus,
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
		polylines = append(polylines, onsiteProtection.GuardLocationToPickupLocationPolylines{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}
	return &polylines
}
