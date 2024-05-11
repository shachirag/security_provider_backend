package vechileHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/vehicle"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get vehicle
// @Tags admin vehicle
// @Description Get vehicle
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "vehicle ID"
// @Produce json
// @Success 200 {object} vehicle.GetVehicleRes
// @Router /admin/vehicle/get-vehicle/{id} [post]
func GetVehicleByID(c *fiber.Ctx) error {
	var (
		vehicleColl = database.GetCollection("vehicle")
	)

	idParam := c.Params("id")
	vehicleID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.GetVehicleRes{
			Status:  false,
			Message: "Invalid vehicle ID",
		})
	}

	filter := bson.M{"_id": vehicleID}

	var vehicleData entity.VehicleEntity
	err = vehicleColl.FindOne(ctx, filter).Decode(&vehicleData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.GetVehicleRes{
			Status:  false,
			Message: "Failed to fetch vehicle data: " + err.Error(),
		})
	}

	itemRes := vehicle.GetVehicleRes{
		Status:  true,
		Message: "Data fetched successfully",
		Data: vehicle.VehicleResponse{
			Id:                          vehicleData.Id,
			Car:                         vehicle.Car(vehicleData.Car),
			Insurance:                   vehicle.Insurance(vehicleData.Insurance),
			Rc:                          vehicle.Rc(vehicleData.Rc),
			Year:                        vehicleData.Year,
			Make:                        vehicleData.Make,
			VehicleIdentificationNumber: vehicleData.VehicleIdentificationNumber,
			Number:                      vehicleData.Number,
			Model:                       vehicleData.Model,
			LicensePlate:                vehicleData.LicensePlate,
			IsDeleted:                   vehicleData.IsDeleted,
			CreatedAt:                   vehicleData.CreatedAt,
			UpdatedAt:                   vehicleData.UpdatedAt,
		},
	}

	return c.Status(fiber.StatusOK).JSON(itemRes)
}
