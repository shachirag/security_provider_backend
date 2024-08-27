package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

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
// @Router /admin/bookings/get-emergency-toasts [put]
func GetAllActiveEmergencyToasts(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		guardColl   = database.GetCollection("securityGuard")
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

	guardIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
				Status:  false,
				Message: "Failed to decode booking data: " + err.Error(),
			})
		}

		if booking.GuardVechileInformation != nil {
			guardIds = append(guardIds, booking.GuardVechileInformation.GuardId)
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
						CurrentLocation: bookings.CurrentLocation{
							Coordinates: emergency.CurrentLocation.Coordinates,
							Type:        emergency.CurrentLocation.Type,
							Address:     emergency.CurrentLocation.Address,
						},
					})
				}
			}
		}
	}

	guardFilter := bson.M{
		"_id": bson.M{
			"$in": guardIds,
		},
	}

	guardCursor, err := guardColl.Find(ctx, guardFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
			Status:  false,
			Message: "Failed to fetch guard data: " + err.Error(),
		})
	}
	defer guardCursor.Close(ctx)

	guardMap := make(map[primitive.ObjectID]bookings.GuardInformation)
	for guardCursor.Next(ctx) {
		var guard entity.SecurityGuardEntity
		if err := guardCursor.Decode(&guard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAllActiveEmergencyToastsResDto{
				Status:  false,
				Message: "Failed to decode guard data: " + err.Error(),
			})
		}
		guardMap[guard.Id] = bookings.GuardInformation{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Image:     guard.Image,
		}
	}

	for i := range bookingData {
		if guardInfo, exists := guardMap[bookingData[i].BookingId]; exists {
			bookingData[i].GuardInformation = guardInfo
		}
	}

	response := bookings.GetAllActiveEmergencyToastsResDto{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    bookingData,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
