package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"

	"security_provider_backend/entity"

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
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guarId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		guarId = booking.GuardVechileInformation.GuardId
	}

	var guard entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guarId}).Decode(&guard)
	if err != nil {
		return c.Status(500).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the guard: " + err.Error(),
		})
	}

	vehicleId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		vehicleId = booking.GuardVechileInformation.VehicleId
	}

	var vehicle entity.VehicleEntity
	err = database.GetCollection("vehicle").FindOne(ctx, bson.M{"_id": vehicleId}).Decode(&vehicle)
	if err != nil {
		return c.Status(500).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the vehicle: " + err.Error(),
		})
	}

	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
	if err != nil {
		return c.Status(500).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the customer: " + err.Error(),
		})
	}

	var securityRidePickupAddress string
	var securityRideDropAddress string
	var onsiteSiteAddress string
	securityRidePolyLines := make([]bookings.PolyLines, len(booking.Location.PolyLine))
	onsitePolyLines := make([]bookings.PolyLines, len(booking.OnSiteLocation.PolyLine))
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []bookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []bookings.OtherLocationsRes
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
			onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
			onsiteLocationLocations = onsiteSiteWillGuardOtherLocation
			for i, line := range booking.Location.PolyLine {
				onsitePolyLines[i] = bookings.PolyLines{
					Lat: line.Lat,
					Lng: line.Lng,
				}
			}
		}
	case "Security Ride Share":
		if booking.Location != nil {
			securityRidePickupAddress = booking.Location.PickUp.PickupAddress
			securityRideDropAddress = booking.Location.Drop.DropAddress
			for i, line := range booking.Location.PolyLine {
				securityRidePolyLines[i] = bookings.PolyLines{
					Lat: line.Lat,
					Lng: line.Lng,
				}
			}
		}
	default:
		// continue
	}

	bookingRes := bookings.GetBookingDetailResDto{
		Id:          booking.Id,
		Type:        booking.Type,
		GuardType:   booking.GuardType,
		TotalAmount: booking.Price.TotalAmount,
		SecurityGuard: &bookings.SecurityGuardDetails{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    guard.PhoneNumber.DialCode,
				CountryCode: guard.PhoneNumber.CountryCode,
				Number:      guard.PhoneNumber.Number,
			},
		},
		Customer: bookings.CustomerInfo{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
		},
		VehicleInformation: &bookings.VehicleInfo{
			Id:        vehicle.Id,
			CarNumber: vehicle.Car.CarNumber,
		},
		SecurityRideShareLocation: &bookings.SecurityRideShareLocation{
			PickUp:    securityRidePickupAddress,
			Drop:      securityRideDropAddress,
			Polylines: securityRidePolyLines,
		},
		OnSiteLocation: &bookings.OnSiteLocation{
			Site: onsiteSiteAddress,
			WillGuardLeaveProperty: bookings.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
			Polylines: onsitePolyLines,
		},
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
			Address: loc.Address,
		}
	}
	return onsiteLocs
}
