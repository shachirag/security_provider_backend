package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-ongoing-bookings [get]
func FetchOngoingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status": "ongoing",
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []bookings.GetBookingRes
	var customerIDs []primitive.ObjectID
	var guardIds []primitive.ObjectID
	var vehicleIds []primitive.ObjectID

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
			vehicleIds = append(vehicleIds, booking.GuardVechileInformation.VehicleId)
		}

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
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
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "no booking type found",
			})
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

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			Type:               booking.Type,
			GuardType:          booking.GuardType,
			Status:             booking.Status,
			SubType:            &subType,
			OngoingStatus:      &booking.OngoingStatus,
			Customer:           bookings.Customer{},
			VehicleInformation: &bookings.VehicleInformation{},
			GuardInformation:   &bookings.GuardInformation{},
			StreamChannelIds: &bookings.StreamChannelIds{
				CustomerAdminChannelId: customerAdminChannelId,
				GuardAdminChannelId:    guardAdminChannelId,
				CustomerGuardChannelId: customerGuardChannelId,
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
			Heading:                                booking.Heading,
			RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
			GuardLastLocationUpdatedTime:           booking.GuardLastLocationUpdatedTime,
			GuardCurrentLocation:                   (*bookings.GuardCurrentLocation)(booking.GuardCurrentLocation),
			GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIDs) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}

	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardIds) > 0 {
		guardDetails, err = dataAccess.FetchGuardDetails(ctx, guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		if i < len(guardIds) {
			guard, exists := guardDetails[guardIds[i]]
			if exists {
				if bookingData[i].GuardInformation != nil {
					bookingData[i].GuardInformation.Id = guard.Id
					bookingData[i].GuardInformation.FirstName = guard.FirstName
					bookingData[i].GuardInformation.LastName = guard.LastName
					bookingData[i].GuardInformation.Image = guard.Image
				}
			}
		}
	}

	var vehicleDetails map[primitive.ObjectID]entity.VehicleEntity
	if len(vehicleIds) > 0 {
		vehicleDetails, err = dataAccess.FetchVehicleDetails(vehicleIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch vehicle details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		if i < len(vehicleIds) {
			vehicle, exists := vehicleDetails[vehicleIds[i]]
			if exists {
				if bookingData[i].VehicleInformation != nil {
					bookingData[i].VehicleInformation.Id = vehicle.Id
					bookingData[i].VehicleInformation.CarNumber = vehicle.Car.AssetNumber
					bookingData[i].VehicleInformation.Image = vehicle.Car.Image
				}
			}
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
