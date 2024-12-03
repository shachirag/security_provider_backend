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

// @Summary Get Sales Agents
// @Tags admin bookings
// @Description Get Sales Agents
// @Produce json
// @Param mainGuardId query string true "main guard ID"
// @Success 200 {object} bookings.GetRemoveGuardsResDto
// @Router /admin/bookings/remove-main-guard [get]
func GetRemoveMainGuardGuardsVehicles(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
	)

	mainGuardId := c.Query("mainGuardId")

	mainGuardObjID, err := primitive.ObjectIDFromHex(mainGuardId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.GuardCustomerResDto{
			Status:  false,
			Message: "Invalid main guard ID",
		})
	}

	filter := bson.M{
		"isDeleted":   false,
		"isAvailable": true,
		"_id":         bson.M{"$ne": mainGuardObjID}, 
	}
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := securityGuardColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetRemoveGuardsResDto{
			Status:  false,
			Message: "Failed to fetch securityGuard data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var securityGuardData []bookings.RemoveGuardsRes
	for cursor.Next(ctx) {
		var securityGuard entity.SecurityGuardEntity
		if err := cursor.Decode(&securityGuard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetRemoveGuardsResDto{
				Status:  false,
				Message: "Failed to decode securityGuard data: " + err.Error(),
			})
		}
		securityGuardData = append(securityGuardData, bookings.RemoveGuardsRes{
			Id:        securityGuard.Id,
			FirstName: securityGuard.FirstName,
			LastName:  securityGuard.LastName,
			Image:     securityGuard.Image,
			AvgRating: securityGuard.Reviews.AvgRating,
		})
	}

	response := bookings.GetRemoveGuardsResDto{
		Status:  true,
		Message: "Successfully fetched available Security Guards data.",
		Data:    securityGuardData,
	}

	if len(securityGuardData) == 0 {
		response.Data = []bookings.RemoveGuardsRes{}
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
