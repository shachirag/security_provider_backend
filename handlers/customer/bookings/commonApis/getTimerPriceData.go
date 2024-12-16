package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	"time"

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
// @Param id path string true "booking ID"
// @Produce json
// @Success 200 {object} onsiteProtection.TimerPriceBookingDetailResDto
// @Router /customer/bookings/get-time-price-detail/{id} [get]
func FetchTimerPriceBookingById(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Params("id")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var onsiteSiteCoordinates []float64
	var entourageLocation []onsiteProtection.MoreLocations
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []onsiteProtection.OtherLocationsRes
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
			if booking.Entourage != nil {
				entourageLocation = ConvertEntityMoreLocationsToEntourageOtherLocations(booking.Entourage.MoreLocations)
			}
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
			Status:  false,
			Message: "Invalid Booking Type",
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

	timerPricePerMinute, err := GetPricePerMinute()
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
			Status:  false,
			Message: "Failed to get price",
		})
	}

	var totalCost float64
	var totalMinutes int64
	if booking.Assist != nil {
		totalCost = booking.Assist.TotalCost
		totalMinutes = booking.Assist.TotalMinutes
	}

	var bookingTimerMainStartTime time.Time
	var bookingTimerMainStatus string
	var bookingTimerMainExtraTimeInMinutes int64
	var bookingTimerMainExtraTimeStatus string
	var bookingTimerMainExtraTimePaymemtStatus string
	var bookingTimerMainExtraTimeTotalPriceAfterExtraTime float64
	if booking.BookingTimerMain != nil {
		bookingTimerMainStartTime = booking.BookingTimerMain.StartTime
		bookingTimerMainStatus = booking.BookingTimerMain.Status
	}

	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		bookingTimerMainExtraTimeInMinutes = booking.BookingTimerMain.ExtraTimer.ExtraTimeInMinutes
		bookingTimerMainExtraTimeStatus = booking.BookingTimerMain.ExtraTimer.Status
		bookingTimerMainExtraTimePaymemtStatus = booking.BookingTimerMain.ExtraTimer.PaymemtStatus
		bookingTimerMainExtraTimeTotalPriceAfterExtraTime = booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
	}

	bookingRes := onsiteProtection.GetTimerPriceBookingDetailResDto{
		Id:          booking.Id,
		Type:        booking.Type,
		TotalAmount: booking.Price.TotalAmount,
		SubType:     booking.SubType,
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
		Entourage: &onsiteProtection.Entourage{
			MoreLocations: entourageLocation,
		},
		DurationInHour: &durationTime,
		DistanceInKm:   distanceInKm,
		TotalPrice:     booking.Price.TotalAmount,
		Assist: &onsiteProtection.AssistDetail{
			TotalPrice:     totalCost,
			TotalMinutes:   totalMinutes,
			PricePerMinute: timerPricePerMinute,
		},
		BookingTimerMain: &onsiteProtection.BookingTimerMainRemaining{
			StartTime: bookingTimerMainStartTime,
			Status:    bookingTimerMainStatus,
			ExtraTimer: &onsiteProtection.ExtraTimerRemaining{
				Status:                   bookingTimerMainExtraTimeStatus,
				PaymemtStatus:            bookingTimerMainExtraTimePaymemtStatus,
				ExtraTimeInMinutes:       bookingTimerMainExtraTimeInMinutes,
				TotalPriceAfterExtraTime: bookingTimerMainExtraTimeTotalPriceAfterExtraTime,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.TimerPriceBookingDetailResDto{
		Status:  true,
		Message: "Booking Detail Fetched Successfully",
		Data:    bookingRes,
	})
}

func GetPricePerMinute() (float64, error) {

	var pricePerMinute entity.MiscTimerPricePerMinuteEntity

	miscColl := database.GetCollection("misc")

	filter := bson.M{
		"_id": "timerPerMinutePrice",
	}
	err := miscColl.FindOne(ctx, filter).Decode(&pricePerMinute)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return 0, nil
		}
		return 0, err
	}

	return pricePerMinute.Price, nil
}
