package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get bookings
// @Tags guard bookings
// @Description Get bookings
// @Produce json
// @Success 200 {object} guardBookings.SecurityRideShareBookingResData
// @Router /guard/bookings/get-securityRideShare-bookings [get]
func GetSecurityRideShareBookings(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "approved",
		"type":   "Security Ride Share",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.SecurityRideShareBookingResData{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	customerIds := []primitive.ObjectID{}
	var bookingData []guardBookings.GetSecurityGuardBookingRes
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.SecurityRideShareBookingResData{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, booking.CustomerId)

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

		var bookingDateTime, bookingFromDateTime, bookingToDateTime *time.Time
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			if booking.OnSiteLocation.IsMulitpleDays.Status {
				if booking.OnSiteLocation.IsMulitpleDays.FromDate != nil {
					bookingFromDateTime = booking.OnSiteLocation.IsMulitpleDays.FromDate
				} else {
					bookingFromDateTime = nil
				}
				if booking.OnSiteLocation.IsMulitpleDays.ToDate != nil {
					bookingToDateTime = booking.OnSiteLocation.IsMulitpleDays.ToDate
				} else {
					bookingToDateTime = nil
				}
			} else {
				if booking.DateTime != nil {
					bookingDateTime = booking.DateTime
				} else {
					bookingDateTime = nil
				}
			}
		} else if booking.Type == "Entourage" && booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil {
			if booking.Entourage.IsMulitpleDays.Status {
				if booking.Entourage.IsMulitpleDays.FromDate != nil {
					bookingFromDateTime = booking.Entourage.IsMulitpleDays.FromDate
				} else {
					bookingFromDateTime = nil
				}
				if booking.Entourage.IsMulitpleDays.ToDate != nil {
					bookingToDateTime = booking.Entourage.IsMulitpleDays.ToDate
				} else {
					bookingToDateTime = nil
				}
			} else {
				if booking.DateTime != nil {
					bookingDateTime = booking.DateTime
				} else {
					bookingDateTime = nil
				}
			}
		} else {
			if booking.DateTime != nil {
				bookingDateTime = booking.DateTime
			} else {
				bookingDateTime = nil
			}
		}

		var isMultileDays *bool
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			isMultileDays = &booking.OnSiteLocation.IsMulitpleDays.Status
		} else if booking.Type == "Entourage" && booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil {
			isMultileDays = &booking.Entourage.IsMulitpleDays.Status
		} else {
			isMultileDays = nil
		}

		bookingData = append(bookingData, guardBookings.GetSecurityGuardBookingRes{
			Id:                  booking.Id,
			Type:                booking.Type,
			SubType:             booking.SubType,
			GuardType:           booking.GuardType,
			BookingDateTime:     bookingDateTime,
			IsMultipleDays:      isMultileDays,
			BookingFromDateTime: bookingFromDateTime,
			BookingToDateTime:   bookingToDateTime,
			TotalAmount:         booking.Price.TotalAmount,
			Status:              booking.Status,
			StreamChannelIds: &guardBookings.StreamChannelIds{
				CustomerAdminChannelId: customerAdminChannelId,
				GuardAdminChannelId:    guardAdminChannelId,
				CustomerGuardChannelId: customerGuardChannelId,
			},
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
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIds) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.SecurityRideShareBookingResData{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIds[i]]
		if exists {
			bookingData[i].Customer.Id = customer.Id
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Image = customer.Image
			bookingData[i].Customer.PhoneNumber.DialCode = customer.PhoneNumber.DialCode
			bookingData[i].Customer.PhoneNumber.CountryCode = customer.PhoneNumber.CountryCode
			bookingData[i].Customer.PhoneNumber.Number = customer.PhoneNumber.Number
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.SecurityRideShareBookingResData{
			Status:  true,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.SecurityRideShareBookingResData{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
