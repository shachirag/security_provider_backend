package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-upcoming-bookings [get]
func FetchUpcomingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")
	// bookingType := c.Query("bookingType")
	// bookingSubType := c.Query("bookingSubType")

	filter := bson.M{
		"status":    "approved",
		"isDeleted": false,
	}

	// if bookingType != "" {
	// 	filter["type"] = bookingType
	// }

	// if bookingSubType != "" {
	// 	filter["guardType"] = bookingSubType
	// }

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []bookings.GetBookingRes
	var customerIDs []primitive.ObjectID

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		var mainGuardInfo *bookings.GuardInformation
		if booking.GuardVechileInformation != nil {
			for _, guard := range booking.GuardVechileInformation.Guards {
				if guard.Role == "leader" {
					mainGuardInfo = &bookings.GuardInformation{
						Id:        guard.Id,
						Image:     guard.Image,
						FirstName: guard.FirstName,
						Role:      guard.Role,
						LastName:  guard.LastName,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    guard.PhoneNumber.DialCode,
							CountryCode: guard.PhoneNumber.CountryCode,
							Number:      guard.PhoneNumber.Number,
						},
					}
					break
				}
			}
		}

		var mainVehicleInfo *bookings.VehicleInformation
		if booking.GuardVechileInformation != nil {
			for _, vehicle := range booking.GuardVechileInformation.Vehicles {
				if vehicle.Role == "main" {
					mainVehicleInfo = &bookings.VehicleInformation{
						Id:          vehicle.Id,
						Image:       vehicle.Image,
						AssetNumber: vehicle.AssetNumber,
						Role:        vehicle.Role,
						Name:        vehicle.Name,
					}
					break
				}
			}
		}

		var adminLocationUnreadCounts int32
		if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
			adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
		}

		customerAdminChannelId := ""
		guardAdminChannelId := ""
		customerGuardChannelId := ""
		var adminUnreadCountsInGuardAdminChannel int64
		var adminLocationUnreadCountsInGuardAdminChannel int64
		var adminUnreadCountsInCustomerAdminChannel int64
		var customerUnreadCountsInCustomerAdminChannel int64
		var customerUnreadCountsInCustomerGuardChannel int64
		var guardUnreadCountsInGuardAdminChannel int64
		var guardUnreadCountsInCustomerGuardChannel int64
		if booking.StreamChannelIds != nil {
			customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
			guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
			customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
			adminLocationUnreadCountsInGuardAdminChannel = int64(adminLocationUnreadCounts)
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
		} else if booking.Type == "Entourage" && booking.Entourage != nil {
			if booking.Entourage.IsMulitpleDays != nil {
				isMultileDays = &booking.Entourage.IsMulitpleDays.Status
			} else {
				b := false
				isMultileDays = &b
			}
		} else {
			isMultileDays = nil
		}

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			BookingGroupId:     booking.BookingGroupId,
			Type:               booking.Type,
			GuardType:          booking.GuardType,
			SubType:            booking.SubType,
			Status:             booking.Status,
			TotalAmount:        &booking.Price.TotalAmount,
			Customer:           bookings.Customer{},
			VehicleInformation: mainVehicleInfo,
			GuardInformation:   mainGuardInfo,
			StreamChannelIds: &bookings.StreamChannelIds{
				CustomerAdminChannelId: customerAdminChannelId,
				GuardAdminChannelId:    guardAdminChannelId,
				CustomerGuardChannelId: customerGuardChannelId,
			},
			IsMultipleDays:      isMultileDays,
			BookingDateTime:     bookingDateTime,
			BookingFromDateTime: bookingFromDateTime,
			BookingToDateTime:   bookingToDateTime,
			GuardAdminChannelUnreadCounts: bookings.GuardAdminChannelUnreadCounts{
				AdminUnreadCounts:         adminUnreadCountsInGuardAdminChannel,
				GuardUnreadCounts:         guardUnreadCountsInGuardAdminChannel,
				AdminLocationUnreadCounts: adminLocationUnreadCountsInGuardAdminChannel,
			},
			CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
				AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
				CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
			},
			CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
				GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
				CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
			},
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIDs) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
