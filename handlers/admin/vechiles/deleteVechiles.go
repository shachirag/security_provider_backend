package vechileHandler

import (
	"context"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/vehicle"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary Delete vechile
// @Description Delete vechile
// @Tags admin vehicle
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "vechile ID"
// @Produce json
// @Success 200 {object} vehicle.DeleteVehicleResDto
// @Router /admin/vehicle/delete-vehicle/{id} [delete]
func DeleteVehicle(c *fiber.Ctx) error {

	var (
		vehicleColl = database.GetCollection("vehicle")
	)

	vehicleID := c.Params("id")
	if vehicleID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "vehicle ID is missing in the request",
		})
	}

	objID, err := primitive.ObjectIDFromHex(vehicleID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "Invalid vehicle ID",
		})
	}

	filter := bson.M{"_id": objID}

	var bookings []entity.BookingEntity
	var bookingFilter = bson.M{
		"guardVechileInformation.vehicles": bson.M{
			"$elemMatch": bson.M{
				"id": objID,
			},
		},
		"isDeleted": false,
		"status":    "approved",
	}

	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "failed to fetch bookings",
		})
	}

	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "Cannot delete vehicle because there are bookings associated with them",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	_, err = vehicleColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.DeleteVehicleResDto{
			Status:  false,
			Message: "Failed to fetch vehicle data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(vehicle.DeleteVehicleResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
