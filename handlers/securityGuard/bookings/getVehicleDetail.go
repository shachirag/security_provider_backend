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

	var itemData entity.VehicleEntity
	err = vehicleColl.FindOne(ctx, filter).Decode(&itemData)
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
			Id:        itemData.Id,
			Car:       guardBookings.Car(itemData.Car),
			Insurance: guardBookings.Insurance(itemData.Insurance),
			Rc:        guardBookings.Rc(itemData.Rc),
		},
	}

	return c.Status(fiber.StatusOK).JSON(itemRes)
}
