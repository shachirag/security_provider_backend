package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetAdminBookingDto(bookingId primitive.ObjectID) *bookings.GetBookingRes {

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

	var adminTotalUnreadMessaegs int32
	var adminTotalUnreadLocations int32
	var adminPendingMessaegs int32
	if booking.Chat.GuardAdminChatRoom != nil {
		adminTotalUnreadMessaegs = booking.Chat.GuardAdminChatRoom.AdminTotalUnreadMessaegs
		adminTotalUnreadLocations = booking.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
		adminPendingMessaegs = booking.Chat.GuardAdminChatRoom.AdminPendingMessaegs
	}

	var customerAdminChatAdminTotalUnreadMessages int32
	var customerAdminChatAdminPendingMessages int32

	if booking.Chat.CustomerAdminChatRoom != nil {
		customerAdminChatAdminTotalUnreadMessages = booking.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs
		customerAdminChatAdminPendingMessages = booking.Chat.CustomerAdminChatRoom.AdminPendingMessaegs
	}

	var cancelTime time.Time
	if booking.CancelBy != nil {
		cancelTime = booking.CancelBy.CancelOn
	}

	bookinObj := bookings.GetBookingRes{
		Id:        booking.Id,
		BookingId: booking.BookingId,
		Type:      booking.Type,
		GuardType: booking.GuardType,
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
		GuardAdminChatRoom: &bookings.GuardAdminChatRoom{
			AdminTotalUnreadMessages:  adminTotalUnreadMessaegs,
			AdminTotalUnreadLocations: adminTotalUnreadLocations,
			AdminPendingMessaegs:      adminPendingMessaegs,
		},
		CustomerAdminChatRoom: &bookings.CustomerAdminChatRoom{
			AdminTotalUnreadMessages: customerAdminChatAdminTotalUnreadMessages,
			AdminPendingMessaegs:     customerAdminChatAdminPendingMessages,
		},
		CancelOn: &cancelTime,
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

	return &bookinObj
}
