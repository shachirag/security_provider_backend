package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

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
		BookingDateTime: &booking.DateTime,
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
			AdminUnreadCounts: adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts: guardUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		AllActiveEmergencyToastsRes:            []bookings.AllActiveEmergencyToastsRes{},
		Heading:                                booking.Heading,
		RemainingDistanceInKm:                  booking.RemainingDistanceInKm,
		GuardLastLocationUpdatedTime:           booking.GuardLastLocationUpdatedTime,
		GuardCurrentLocation:                   (*bookings.GuardCurrentLocation)(booking.GuardCurrentLocation),
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
	}

	if booking.GuardVechileInformation != nil {
		var guard entity.SecurityGuardEntity
		guardFilter := bson.M{
			"_id": booking.GuardVechileInformation.GuardId,
		}

		err = database.GetCollection("securityGuard").FindOne(ctx, guardFilter).Decode(&guard)
		if err != nil {
			return nil
		}

		var vehicle entity.VehicleEntity
		vehicleFilter := bson.M{
			"_id": booking.GuardVechileInformation.VehicleId,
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
			CarNumber: vehicle.Car.CarNumber,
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
