package websocket

import (
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetCustomerBookingDto(bookingId primitive.ObjectID, isAcceptRoute bool) *onsiteProtection.GetApprovedBookingsRes {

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

	var status string
	var totalMinutes int64
	if booking.Assist != nil {
		status = booking.Assist.Status
		totalMinutes = booking.Assist.TotalMinutes
	}

	var lastTimerStartTime string
	if booking.Assist != nil && len(booking.Assist.Timer) > 0 {
		lastTimerStartTime = booking.Assist.Timer[len(booking.Assist.Timer)-1].StartTime.String()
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

	abc, _ := json.Marshal(booking)
	fmt.Println(string(abc))
	fmt.Println(booking)

	bookinObj := onsiteProtection.GetApprovedBookingsRes{
		Id:              booking.Id,
		BookingId:       booking.BookingId,
		Type:            booking.Type,
		GuardType:       booking.GuardType,
		IsAcceptRoute:   isAcceptRoute,
		SubType:         booking.SubType,
		BookingDateTime: booking.DateTime,
		Status:          booking.Status,
		TotalAmount:     booking.Price.TotalAmount,
		DurationInHour:  &durationTime,
		DistanceInKm:    distanceInKm,
		OngoingStatus:   booking.OngoingStatus,
		StreamChannelIds: &onsiteProtection.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: onsiteProtection.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts: adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts: guardUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: onsiteProtection.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: onsiteProtection.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		Assist: &onsiteProtection.Assist{
			Status:             status,
			TotalMinutes:       totalMinutes,
			LastTimerStartTime: lastTimerStartTime,
		},
		BookingTimerMain: &onsiteProtection.BookingTimerMain{
			IsCustomerGivePermissionToEndTrip: bookingTimerMainIsCustomerGivePermissionToEndTrip,
			StartTime:                         bookingTimerMainStartTime,
			Status:                            bookingTimerMainStatus,
			ExtraTimer: &onsiteProtection.ExtraTimer{
				Status:                   bookingTimerMainExtraTimeStatus,
				PaymemtStatus:            bookingTimerMainExtraTimePaymemtStatus,
				ExtraTimeInMinutes:       bookingTimerMainExtraTimeInMinutes,
				TotalPriceAfterExtraTime: bookingTimerMainExtraTimeTotalPriceAfterExtraTime,
			},
		},
	}

	if booking.GuardVechileInformation != nil {
		var leaderGuard *entity.Guards
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guard.Role == "leader" {
				leaderGuard = &guard
				break
			}
		}

		bookinObj.SecurityGuard = onsiteProtection.SecurityGuard{
			Id:        leaderGuard.Id,
			FirstName: leaderGuard.FirstName,
			LastName:  leaderGuard.LastName,
			Image:     leaderGuard.Image,
			Role:      leaderGuard.Role,
		}
	}

	return &bookinObj
}
