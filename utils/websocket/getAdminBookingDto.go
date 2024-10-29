package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetAdminBookingDto(bookingId primitive.ObjectID, isAcceptRoute bool) *bookings.GetBookingRes {

	var booking entity.BookingEntity

	filter := bson.M{
		"_id": bookingId,
	}
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return nil
	}

	var customer entity.CustomerEntity

	customerFilter := bson.M{
		"_id": booking.CustomerId,
	}

	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return nil
	}

	var cancelby string
	if booking.CancelBy != nil {
		cancelby = booking.CancelBy.Type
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
		return nil
	}

	var adminLocationUnreadCounts int32
	if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
		adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
	}

	customerAdminChannelId := ""
	guardAdminChannelId := ""
	customerGuardChannelId := ""
	var adminUnreadCountsInGuardAdminChannel int64
	var adminUnreadCountsInCustomerAdminChannel int64
	var adminLocationUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerGuardChannel int64
	var guardUnreadCountsInGuardAdminChannel int64
	var guardUnreadCountsInCustomerGuardChannel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		adminLocationUnreadCountsInCustomerAdminChannel = int64(adminLocationUnreadCounts)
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

	bookinObj := bookings.GetBookingRes{
		Id:            booking.Id,
		BookingId:     booking.BookingId,
		Type:          booking.Type,
		GuardType:     booking.GuardType,
		IsAcceptRoute: isAcceptRoute,
		Customer: bookings.Customer{
			Id:   customer.Id,
			Name: customer.Name,
		},
		Status:          booking.Status,
		TotalAmount:     &booking.Price.TotalAmount,
		BookingDateTime: booking.DateTime,
		SubType:         booking.SubType,
		OngoingStatus:   &booking.OngoingStatus,
		CompletedOn:     booking.CompletedBookingDateTime,
		CancelBy:        &cancelby,
		StreamChannelIds: &bookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: bookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts:         adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts:         guardUnreadCountsInGuardAdminChannel,
			AdminLocationUnreadCounts: adminLocationUnreadCountsInCustomerAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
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
		AllActiveEmergencyToastsRes:            []bookings.AllActiveEmergencyToastsRes{},
		Heading:                                booking.Heading,
		RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
		GuardLastLocationUpdatedTime:           booking.GuardLastLocationUpdatedTime,
		GuardCurrentLocation:                   (*bookings.GuardCurrentLocation)(booking.GuardCurrentLocation),
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
	}

	var guard entity.SecurityGuardEntity
	var guardId primitive.ObjectID
	var vehcileId primitive.ObjectID
	if booking.GuardVechileInformation != nil {
		guardId = booking.GuardVechileInformation.GuardId
		vehcileId = booking.GuardVechileInformation.VehicleId

		guardFilter := bson.M{
			"_id": guardId,
		}

		err = database.GetCollection("securityGuard").FindOne(ctx, guardFilter).Decode(&guard)
		if err != nil {
			return nil
		}

		var vehicle entity.VehicleEntity
		vehicleFilter := bson.M{
			"_id": vehcileId,
		}

		err = database.GetCollection("vehicle").FindOne(ctx, vehicleFilter).Decode(&vehicle)
		if err != nil {
			return nil
		}
		bookinObj.GuardInformation = &bookings.GuardInformation{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Image:     guard.Image,
		}
		bookinObj.VehicleInformation = &bookings.VehicleInformation{
			Id:        vehicle.Id,
			CarNumber: vehicle.Car.AssetNumber,
			Image:     vehicle.Car.Image,
		}
	}

	if booking.Emergency != nil && len(*booking.Emergency) > 0 {
		for _, emergency := range *booking.Emergency {
			if !emergency.IsAdminClickOk {
				bookinObj.AllActiveEmergencyToastsRes = append(bookinObj.AllActiveEmergencyToastsRes, bookings.AllActiveEmergencyToastsRes{
					Id:             emergency.Id,
					BookingId:      booking.Id,
					Status:         emergency.Status,
					EmergencyName:  emergency.EmergencyName,
					IsAdminClickOk: emergency.IsAdminClickOk,
					IsAlertActive:  emergency.IsAlertActive,
					CurrentLocation: bookings.CurrentLocation{
						Coordinates: emergency.CurrentLocation.Coordinates,
						Type:        emergency.CurrentLocation.Type,
						Address:     emergency.CurrentLocation.Address,
					},
					GuardInformation: bookings.GuardInformation{
						Id:        guard.Id,
						FirstName: guard.FirstName,
						LastName:  guard.LastName,
						Image:     guard.Image,
					},
				})
			}
		}
	}

	return &bookinObj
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
