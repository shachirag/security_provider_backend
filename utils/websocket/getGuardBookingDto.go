package websocket

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetGuardBookingDto(bookingId primitive.ObjectID, isAcceptRoute bool, isOverTime bool) *guardBookings.GetSecurityGuardBookingRes {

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

	var timerOtp string
	var status string
	var totalMinutes int64
	if booking.Assist != nil {
		status = booking.Assist.Status
		totalMinutes = booking.Assist.TotalMinutes
		timerOtp = booking.Assist.TimerOtp
	}

	var lastTimerStartTime string
	if booking.Assist != nil && len(booking.Assist.Timer) > 0 {
		lastTimerStartTime = booking.Assist.Timer[len(booking.Assist.Timer)-1].StartTime.String()
	}

	var emergencyData *guardBookings.Emergency
	if booking.Emergency != nil && len(*booking.Emergency) > 0 {
		for _, emergency := range *booking.Emergency {
			if emergency.IsAlertActive {
				emergencyData = &guardBookings.Emergency{
					IsAdminClickOk: emergency.IsAdminClickOk,
				}
			}
		}
	}

	var bookingTimerMainIsCustomerGivePermissionToEndTrip bool
	var bookingTimerMainStartTime time.Time
	var bookingTimerMainStatus string
	var bookingTimerMainExtraTimeInMinutes int64
	var bookingTimerMainExtraTimeStatus string
	var bookingTimerMainExtraTimePaymemtStatus string
	var bookingTimerMainExtraTimeTotalPriceAfterExtraTime float64
	if booking.BookingTimerMain != nil {
		bookingTimerMainIsCustomerGivePermissionToEndTrip = booking.BookingTimerMain.IsCustomerGivePermissionToEndTrip
		bookingTimerMainStartTime = booking.BookingTimerMain.StartTime
		bookingTimerMainStatus = booking.BookingTimerMain.Status
	}

	if booking.BookingTimerMain != nil && booking.BookingTimerMain.ExtraTimer != nil {
		bookingTimerMainExtraTimeInMinutes = booking.BookingTimerMain.ExtraTimer.ExtraTimeInMinutes
		bookingTimerMainExtraTimeStatus = booking.BookingTimerMain.ExtraTimer.Status
		bookingTimerMainExtraTimePaymemtStatus = booking.BookingTimerMain.ExtraTimer.PaymemtStatus
		bookingTimerMainExtraTimeTotalPriceAfterExtraTime = booking.BookingTimerMain.ExtraTimer.TotalPriceAfterExtraTime
	}

	var guardInfo []guardBookings.SecurityGuardDetails
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			guardInfo = append(guardInfo, guardBookings.SecurityGuardDetails{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Email:     guard.Email,
				Role:      guard.Role,
				PhoneNumber: guardBookings.PhoneNumber{
					DialCode:    guard.PhoneNumber.DialCode,
					Number:      guard.PhoneNumber.Number,
					CountryCode: guard.PhoneNumber.CountryCode,
				},
			})
		}
	}

	bookinObj := guardBookings.GetSecurityGuardBookingRes{
		Id:            booking.Id,
		Type:          booking.Type,
		GuardType:     booking.GuardType,
		OngoingStatus: booking.OngoingStatus,
		IsAcceptRoute: isAcceptRoute,
		IsOverTime:    isOverTime,
		Customer: guardBookings.CustomerData{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
		},
		SecurityGuardDetails: &guardInfo,
		Status:               booking.Status,
		TotalAmount:          booking.Price.TotalAmount,
		BookingDateTime:      booking.DateTime,
		SubType:              booking.SubType,
		StreamChannelIds: &guardBookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		// IsSendNormalGuardSocket: isSendNormalGuardSocket,
		GuardAdminChannelUnreadCounts: guardBookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts: adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts: guardUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: guardBookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: guardBookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		Assist: &guardBookings.Assist{
			TimerOtp:           timerOtp,
			Status:             status,
			TotalMinutes:       totalMinutes,
			LastTimerStartTime: lastTimerStartTime,
		},
		Emergency: emergencyData,
		BookingTimerMain: &guardBookings.BookingTimerMain{
			IsCustomerGivePermissionToEndTrip: bookingTimerMainIsCustomerGivePermissionToEndTrip,
			StartTime:                         bookingTimerMainStartTime,
			Status:                            bookingTimerMainStatus,
			ExtraTimer: &guardBookings.ExtraTimer{
				Status:                   bookingTimerMainExtraTimeStatus,
				PaymemtStatus:            bookingTimerMainExtraTimePaymemtStatus,
				ExtraTimeInMinutes:       bookingTimerMainExtraTimeInMinutes,
				TotalPriceAfterExtraTime: bookingTimerMainExtraTimeTotalPriceAfterExtraTime,
			},
		},
	}

	return &bookinObj
}
