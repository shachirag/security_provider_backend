package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get Sales Agents
// @Tags admin booking
// @Description Get Sales Agents
// @Produce json
// @Success 200 {object} bookings.GetAvailableGuardsVehiclesResDto
// @Router /admin/bookings/get-available-guardsVehicles [get]
func GetAvailableGuardsVehicles(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		vehicleColl       = database.GetCollection("vehicle")
	)
	filter := bson.M{"isDeleted": false, "isAvailable": true}
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := securityGuardColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
			Status:  false,
			Message: "Failed to fetch securityGuard data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var securityGuardData []bookings.AvailableGuards
	for cursor.Next(ctx) {
		var securityGuard entity.SecurityGuardEntity
		if err := cursor.Decode(&securityGuard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
				Status:  false,
				Message: "Failed to decode securityGuard data: " + err.Error(),
			})
		}
		securityGuardData = append(securityGuardData, bookings.AvailableGuards{
			Id:        securityGuard.Id,
			FirstName: securityGuard.FirstName,
			LastName:  securityGuard.LastName,
			Image:     securityGuard.Image,
			AvgRating: securityGuard.Reviews.AvgRating,
		})
	}

	vehicleCursor, err := vehicleColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
			Status:  false,
			Message: "Failed to fetch vehicle data: " + err.Error(),
		})
	}
	defer vehicleCursor.Close(ctx)

	var vehicleData []bookings.AvailableVehicles
	for vehicleCursor.Next(ctx) {
		var vehicle entity.VehicleEntity
		if err := vehicleCursor.Decode(&vehicle); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GetAvailableGuardsVehiclesResDto{
				Status:  false,
				Message: "Failed to decode vehicle data: " + err.Error(),
			})
		}
		vehicleData = append(vehicleData, bookings.AvailableVehicles{
			Id:        vehicle.Id,
			CarName:   vehicle.Car.Brand,
			CarNumber: vehicle.Car.CarNumber,
			Image:     vehicle.Car.Image,
		})
	}

	response := bookings.GetAvailableGuardsVehiclesResDto{
		Status:  true,
		Message: "Successfully fetched available Security Guards data.",
		Data: bookings.AvailableGuardsVehiclesRes{
			AvailableGuards:   securityGuardData,
			AvailableVehicles: vehicleData,
		},
	}

	if len(securityGuardData) == 0 {
		response.Data.AvailableGuards = []bookings.AvailableGuards{}
	}
	if len(vehicleData) == 0 {
		response.Data.AvailableVehicles = []bookings.AvailableVehicles{}
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
