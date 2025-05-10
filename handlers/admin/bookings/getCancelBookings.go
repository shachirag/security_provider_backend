package bookingsHandler

import (
	"math"
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Produce json
// @Success 200 {object} bookings.GetCancelledBookingsPaginationRes
// @Router /admin/bookings/get-cancelled-bookings [get]
func FetchCancelledBookingsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	// bookingType := c.Query("bookingType")
	// bookingSubType := c.Query("bookingSubType")

	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":    "rejected",
		"isDeleted": false,
	}

	// if bookingType != "" {
	// 	filter["type"] = bookingType
	// }

	// if bookingSubType != "" {
	// 	filter["guardType"] = bookingSubType
	// }

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := bookingColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GetCancelledBookingsPaginationRes{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := bookings.CancelledBookingsPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		BookingsRes: []bookings.GetBookingRes{},
	}

	customerIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		err := cursor.Decode(&booking)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, booking.CustomerId)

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

		var cancelBy string
		if booking.CancelBy != nil {
			cancelBy = booking.CancelBy.Type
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

		appointmentRes := bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			BookingGroupId:     booking.BookingGroupId,
			Status:             booking.Status,
			IsMultipleDays:     isMultileDays,
			VehicleInformation: mainVehicleInfo,
			GuardInformation:   mainGuardInfo,
			CancelBy:           &cancelBy,
		}
		response.BookingsRes = append(response.BookingsRes, appointmentRes)

	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIds) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range response.BookingsRes {
		if i < len(customerIds) {
			customer, exists := customerDetails[customerIds[i]]
			if exists {
				response.BookingsRes[i].Customer.Name = customer.Name
				response.BookingsRes[i].Customer.Id = customer.Id
			}
		}
	}

	totalCount, err := bookingColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetCancelledBookingsPaginationRes{
			Status:  false,
			Message: "Failed to count bookings: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := bookings.GetCancelledBookingsPaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
