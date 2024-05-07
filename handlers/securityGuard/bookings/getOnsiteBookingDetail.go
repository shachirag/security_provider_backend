package guardBookingHandler

import (
	"security_provider_backend/database"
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

	guarId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		guarId = booking.GuardVechileInformation.GuardId
	}

	var guard entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guarId}).Decode(&guard)
	if err != nil {
		return c.Status(500).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the guard: " + err.Error(),
		})
	}

	vehicleId := primitive.ObjectID{}
	if booking.GuardVechileInformation != nil {
		vehicleId = booking.GuardVechileInformation.VehicleId
	}

	var vehicle entity.VehicleEntity
	vehicleFilter := bson.M{
		"_id": vehicleId,
	}
	err = database.GetCollection("vehicle").FindOne(ctx, vehicleFilter).Decode(&vehicle)
	if err != nil {
		return c.Status(500).JSON(guardBookings.OnsiteBookingDetailResDto{
			Status:  false,
			Message: "Internal server error, while getting the vehicle: " + err.Error(),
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

	var guardTotalUnreadMessaegs int32
	if booking.Chat.GuardAdminChatRoom != nil {
		guardTotalUnreadMessaegs = booking.Chat.GuardAdminChatRoom.GuardTotalUnreadMessaegs
	}

	var customerGuardChatGuardTotalUnreadMessages int32
	if booking.Chat.CustomerGuardChatRoom != nil {
		customerGuardChatGuardTotalUnreadMessages = booking.Chat.CustomerGuardChatRoom.GuardTotalUnreadMessaegs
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
		},
		VehicleDetails: guardBookings.VehicleDetails{
			Id:        vehicle.Id,
			Name:      vehicle.Car.Brand,
			CarNumber: vehicle.Car.CarNumber,
			Image:     vehicle.Car.Image,
		},
		GuardDetails: guardBookings.GuardDetails{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Image:     guard.Image,
		},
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
		GuradAdminChatRoom: guardBookings.GuradAdminChatRoom{
			GuardTotalUnreadMessages: guardTotalUnreadMessaegs,
		},
		CustomerGuradChatRoom: guardBookings.CustomerGuradChatRoom{
			GuardTotalUnreadMessages: customerGuardChatGuardTotalUnreadMessages,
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
