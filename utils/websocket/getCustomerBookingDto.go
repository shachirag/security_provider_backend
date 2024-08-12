package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetCustomerBookingDto(bookingId primitive.ObjectID) *onsiteProtection.GetApprovedBookingsRes {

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

	var durationTime int64
	if booking.Price.DurationPrice != nil {
		durationTime = booking.Price.DurationPrice.DurationInHour
	}

	var distanceInKm float64
	if booking.Price.DistancePrice != nil {
		distanceInKm = booking.Price.DistancePrice.DistanceInKm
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

	bookinObj := onsiteProtection.GetApprovedBookingsRes{
		Id:              booking.Id,
		Type:            booking.Type,
		GuardType:       booking.GuardType,
		SubType:         booking.SubType,
		BookingDateTime: booking.DateTime,
		Status:          booking.Status,
		TotalAmount:     booking.Price.TotalAmount,
		DurationInHour:  &durationTime,
		DistanceInKm:    distanceInKm,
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

		bookinObj.SecurityGuard = onsiteProtection.SecurityGuard{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Image:     guard.Image,
		}
	}

	return &bookinObj
}
