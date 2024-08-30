package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Update admin
// @Description Update admin
// @Tags admin authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} bookings.GetUpdateEmergencyToastResDto
// @Router /admin/bookings/get-emergency-toasts [get]
func GetAllActiveEmergencyToasts(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		bookingData []bookings.AllActiveEmergencyToastsRes
	)

	filter := bson.M{
		"emergency": bson.M{
			"$elemMatch": bson.M{
				"isAdminClickOk": false,
			},
		},
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	guardIdMap := make(map[primitive.ObjectID]struct{})
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		if booking.GuardVechileInformation != nil && !booking.GuardVechileInformation.GuardId.IsZero() {
			guardIdMap[booking.GuardVechileInformation.GuardId] = struct{}{}
		}

		if booking.Emergency != nil && len(*booking.Emergency) > 0 {
			for _, emergency := range *booking.Emergency {
				if !emergency.IsAdminClickOk {
					bookingData = append(bookingData, bookings.AllActiveEmergencyToastsRes{
						Id:             emergency.Id,
						BookingId:      booking.Id,
						Status:         emergency.Status,
						EmergencyName:  emergency.EmergencyName,
						IsAdminClickOk: emergency.IsAdminClickOk,
						IsAlertActive:  emergency.IsAlertActive,
						CurrentLocation: bookings.CurrentLocation{
							Coordinates: emergency.CurrentLocation.Coordinates,
							Type:        emergency.CurrentLocation.Type,
							Address:     emergency.CurrentLocation.Address,
						},
						GuardInformation: bookings.GuardInformation{
							Id: booking.GuardVechileInformation.GuardId,
						},
					})
				}
			}
		}
	}

	var guardIds []primitive.ObjectID
	for id := range guardIdMap {
		guardIds = append(guardIds, id)
	}

	var guardDetails map[primitive.ObjectID]entity.SecurityGuardEntity
	if len(guardIds) > 0 {
		guardDetails, err = dataAccess.FetchGuardDetails(ctx, guardIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
				Status:  false,
				Message: "Failed to fetch guard details: " + err.Error(),
			})
		}

		for i := range bookingData {
			guard, exists := guardDetails[bookingData[i].GuardInformation.Id]
			if exists {
				bookingData[i].GuardInformation = bookings.GuardInformation{
					Id:        guard.Id,
					FirstName: guard.FirstName,
					LastName:  guard.LastName,
					Image:     guard.Image,
				}
			}
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.GetAllActiveEmergencyToastsResDto{
			Status:  true,
			Message: "No Past Bookings data found.",
		})
	}

	response := bookings.GetAllActiveEmergencyToastsResDto{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    bookingData,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
