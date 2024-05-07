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

	var customerTotalUnreadMessaegs int32
	var customerPendingMessaegs int32
	if booking.Chat.CustomerAdminChatRoom != nil {
		customerPendingMessaegs = booking.Chat.CustomerAdminChatRoom.CustomerPendingMessaegs
		customerTotalUnreadMessaegs = booking.Chat.CustomerAdminChatRoom.CustomerTotalUnreadMessaegs
	}

	var customerGuardChatCustomerTotalUnreadMessages int32
	var customerGuardChatCustomerPendingMessages int32
	if booking.Chat.CustomerGuardChatRoom != nil {
		customerGuardChatCustomerTotalUnreadMessages = booking.Chat.CustomerGuardChatRoom.CustomerTotalUnreadMessaegs
		customerGuardChatCustomerPendingMessages = booking.Chat.CustomerGuardChatRoom.CustomerPendingMessaegs
	}

	var distanceInKm float64
	if booking.Price.DistancePrice != nil {
		distanceInKm = booking.Price.DistancePrice.DistanceInKm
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
		CustomerAdminChatRoom: onsiteProtection.CustomerAdminChatRoom{
			CustomerTotalUnreadMessages: customerTotalUnreadMessaegs,
			CustomerPendingMessages:     customerPendingMessaegs,
		},
		CustomerGuradChatRoom: onsiteProtection.CustomerGuradChatRoom{
			CustomerTotalUnreadMessages: customerGuardChatCustomerTotalUnreadMessages,
			CustomerPendingMessages:     customerGuardChatCustomerPendingMessages,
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
