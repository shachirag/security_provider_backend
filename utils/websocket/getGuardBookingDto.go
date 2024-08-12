package websocket

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetGuardBookingDto(bookingId primitive.ObjectID) *guardBookings.GetSecurityGuardBookingRes {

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

	customerAdminChannelId := ""
	guardAdminChannelId := ""
	customerGuardChannelId := ""
	var guardUnreadCountsInGuardAdminCahnnel int64
	var guardUnreadCountsInCustomerGuardCahnnel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		guardUnreadCountsInGuardAdminCahnnel = booking.StreamChannelIds.GuardAdminChannel.GuardUnreadCounts
		guardUnreadCountsInCustomerGuardCahnnel = booking.StreamChannelIds.CustomerGuardChannel.GuardUnreadCounts
	}
	bookinObj := guardBookings.GetSecurityGuardBookingRes{
		Id:        booking.Id,
		Type:      booking.Type,
		GuardType: booking.GuardType,
		Customer: guardBookings.CustomerData{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
		},
		Status:          booking.Status,
		TotalAmount:     booking.Price.TotalAmount,
		BookingDateTime: booking.DateTime,
		SubType:         booking.SubType,
		StreamChannelIds: &guardBookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: guardBookings.GuardAdminChannelUnreadCounts{
			GuardUnreadCounts: guardUnreadCountsInGuardAdminCahnnel,
		},
		CustomerGuardChannelUnreadCounts: guardBookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts: guardUnreadCountsInCustomerGuardCahnnel,
		},
	}

	return &bookinObj
}
