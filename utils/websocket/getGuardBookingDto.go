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

	var guardTotalUnreadMessaegs int32
	var guardPendingMessaeges int32

	if booking.Chat.GuardAdminChatRoom != nil {
		guardTotalUnreadMessaegs = booking.Chat.GuardAdminChatRoom.GuardTotalUnreadMessaegs
		guardPendingMessaeges = booking.Chat.GuardAdminChatRoom.GuardPendingMessaegs
	}

	var customerGuardChatGuardTotalUnreadMessages int32
	var customerGuardChatGuardPendingMessages int32
	if booking.Chat.CustomerGuardChatRoom != nil {
		customerGuardChatGuardPendingMessages = booking.Chat.CustomerGuardChatRoom.GuardPendingMessaegs
		customerGuardChatGuardTotalUnreadMessages = booking.Chat.CustomerGuardChatRoom.GuardTotalUnreadMessaegs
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
		GuradAdminChatRoom: &guardBookings.GuradAdminChatRoom{
			GuardTotalUnreadMessages: guardTotalUnreadMessaegs,
			GuardPendingMessaeges:    guardPendingMessaeges,
		},
		CustomerGuradChatRoom: &guardBookings.CustomerGuradChatRoom{
			GuardTotalUnreadMessages: customerGuardChatGuardTotalUnreadMessages,
			GuardPendingMessaeges:    customerGuardChatGuardPendingMessages,
		},
	}

	return &bookinObj
}
