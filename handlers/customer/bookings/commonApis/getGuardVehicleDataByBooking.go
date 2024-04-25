package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	middleware "security_provider_backend/dto/middleware"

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

	var polylines []onsiteProtection.Polylines
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			for _, line := range booking.OnSiteLocation.PolyLine {
				polyline := onsiteProtection.Polylines{
					Lat: line.Lat,
					Lng: line.Lng,
				}
				polylines = append(polylines, polyline)
			}
		}
	case "Security Ride Share":
		if booking.Location != nil {
			for _, line := range booking.Location.PolyLine {
				polyline := onsiteProtection.Polylines{
					Lat: line.Lat,
					Lng: line.Lng,
				}
				polylines = append(polylines, polyline)
			}
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.BookingCustomerResDto{
			Status:  false,
			Message: "Invalid booking type",
		})
	}

	var customerTotalUnreadMessaegs int32
	if booking.Chat.CustomerGuardChatRoom != nil {
		customerTotalUnreadMessaegs = booking.Chat.CustomerGuardChatRoom.CustomerTotalUnreadMessaegs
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
		VehicleInformation: onsiteProtection.VehicleInformation{
			Id:        vehicle.Id,
			Image:     vehicle.Car.Image,
			CarNumber: vehicle.Car.CarNumber,
		},
		CustomerTotalUnreadMessages: customerTotalUnreadMessaegs,
		Polylines:                   polylines,
		Otp:                         booking.Otp,
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.BookingCustomerResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    guardVehicleRes,
	})
}
