package bookingsHandler

import (
	"fmt"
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
// @Param bookingType query string false "search by type"
// @Param bookingSubType query string false "search by subType"
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-upcoming-bookings [get]
func FetchUpcomingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")
	bookingType := c.Query("bookingType")
	bookingSubType := c.Query("bookingSubType")

	filter := bson.M{
		"status": "approved",
	}

	if bookingType != "" {
		filter["type"] = bookingType
	}

	if bookingSubType != "" {
		subTypeExists, err := bookingColl.CountDocuments(ctx, bson.M{"subType": bson.M{"$exists": true}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCompletedBookingsPaginationRes{
				Status:  false,
				Message: "Error checking subType existence: " + err.Error(),
			})
		}

		if subTypeExists > 0 {
			filter["subType"] = bookingSubType
		} else {
			filter["guardType"] = bookingSubType
		}
	}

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
		fmt.Println("80")
		customerIDs = append(customerIDs, booking.CustomerId)
		fmt.Println("82")
		var leaderGuard *entity.Guards
		if booking.GuardVechileInformation != nil {
			for _, guard := range booking.GuardVechileInformation.Guards {
				if guard.Role == "leader" {
					leaderGuard = &guard
					break
				}
			}
		}
		fmt.Println("92")
		var mainVehicle *entity.Vehicles
		if booking.GuardVechileInformation != nil {
			for _, vehicle := range booking.GuardVechileInformation.Vehicles {
				if vehicle.Role == "main" {
					mainVehicle = &vehicle
					break
				}
			}
		}
		fmt.Println("102")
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
		fmt.Println("130")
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
		} else {
			if booking.DateTime != nil {
				bookingDateTime = booking.DateTime
			} else {
				bookingDateTime = nil
			}
		}
		fmt.Println("158")
		var isMultileDays *bool
		if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
			isMultileDays = &booking.OnSiteLocation.IsMulitpleDays.Status
		} else {
			isMultileDays = nil
		}
		fmt.Println("165")
		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:             booking.Id,
			BookingId:      booking.BookingId,
			BookingGroupId: booking.BookingGroupId,
			Type:           booking.Type,
			GuardType:      booking.GuardType,
			SubType:        booking.SubType,
			Status:         booking.Status,
			TotalAmount:    &booking.Price.TotalAmount,
			Customer:       bookings.Customer{},
			VehicleInformation: &bookings.VehicleInformation{
				Id:          mainVehicle.Id,
				AssetNumber: mainVehicle.AssetNumber,
				Image:       mainVehicle.Image,
				Role:        mainVehicle.Role,
			},
			GuardInformation: &bookings.GuardInformation{
				Id:        leaderGuard.Id,
				FirstName: leaderGuard.FirstName,
				LastName:  leaderGuard.LastName,
				Image:     leaderGuard.Image,
				Role:      leaderGuard.Role,
			},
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
	fmt.Println("213")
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
	fmt.Println("224")
	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}
	fmt.Println("232")
	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}
	fmt.Println("239")
	return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
