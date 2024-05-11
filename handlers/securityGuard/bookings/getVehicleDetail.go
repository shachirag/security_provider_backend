package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get vehicle
// @Tags guard bookings
// @Description Get vehicle
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "vehicle ID"
// @Produce json
// @Success 200 {object} guardBookings.GetVehicleRes
// @Router /guard/bookings/get-vehicle/{id} [get]
func GetVehicleByID(c *fiber.Ctx) error {
	var (
		vehicleColl = database.GetCollection("vehicle")
	)

	idParam := c.Params("id")
	vehicleID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.GetVehicleRes{
			Status:  false,
			Message: "Invalid vehicle ID",
		})
	}

	filter := bson.M{"_id": vehicleID}

	var vehicleData entity.VehicleEntity
	err = vehicleColl.FindOne(ctx, filter).Decode(&vehicleData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.GetVehicleRes{
			Status:  false,
			Message: "Failed to fetch vehicle data: " + err.Error(),
		})
	}

	itemRes := guardBookings.GetVehicleRes{
		Status:  true,
		Message: "Data fetched successfully",
		Data: guardBookings.VehicleResponse{
			Id:                          vehicleData.Id,
			Car:                         guardBookings.Car(vehicleData.Car),
			Insurance:                   guardBookings.Insurance(vehicleData.Insurance),
			Rc:                          guardBookings.Rc(vehicleData.Rc),
			Year:                        vehicleData.Year,
			Make:                        vehicleData.Make,
			VehicleIdentificationNumber: vehicleData.VehicleIdentificationNumber,
			Number:                      vehicleData.Number,
			Model:                       vehicleData.Model,
			LicensePlate:                vehicleData.LicensePlate,
		},
	}

	return c.Status(fiber.StatusOK).JSON(itemRes)
}
