package vechileHandler

import (
	"fmt"
	"security_provider_backend/database"
	vehicle "security_provider_backend/dto/admin/vehicle"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update admin
// @Description Update admin
// @Tags admin vehicle
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Param admin formData vehicle.UpdateVehicleReqDto true "Update data of admin"
// @Param newVehicleImage formData file false "newVehicleImage"
// @Param newRc formData file false "newRc"
// @Param newInsurance formData file false "newInsurance"
// @Produce json
// @Success 200 {object} vehicle.UpdateVehicleResDto
// @Router /admin/vehicle/update-vehicle/{id} [put]
func UpdateVehicle(c *fiber.Ctx) error {

	var (
		vehicleColl = database.GetCollection("vehicle")
		vehicleData entity.VehicleEntity
		data        vehicle.UpdateVehicleReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	vehicleID := c.Params("id")

	objVehicleID, err := primitive.ObjectIDFromHex(vehicleID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Invalid objVehicleID format",
		})
	}

	filter := bson.M{"_id": objVehicleID}
	result := vehicleColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "vehicle not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(&vehicleData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Failed to decode vehicle data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newVehicleImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldCarImage
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to open car image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("vehicle/%v-image%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to upload car image to S3: " + err.Error(),
			})
		}
	}

	rcFormFile, err := c.FormFile("newRc")
	var rcURL string
	if err != nil {
		rcURL = data.OldRcDoc
	} else {
		file, err := rcFormFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to open rc file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("rc/%v-doc%s", id.Hex(), formFile.Filename)

		rcURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to upload rc to S3: " + err.Error(),
			})
		}
	}

	insuranceFormFile, err := c.FormFile("newInsurance")
	var insuranceURL string
	if err != nil {
		insuranceURL = data.OldInsuranceDoc
	} else {
		file, err := insuranceFormFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to open insurance file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("insurance/%v-doc%s", id.Hex(), formFile.Filename)

		insuranceURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
				Status:  false,
				Message: "Failed to upload insurance to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"car.carNumber":             data.CarNumber,
			"car.brand":                 data.Brand,
			"car.image":                 imageURL,
			"insurance.insuranceNumber": data.InsuranceNumber,
			"insurance.insuranceDoc":    insuranceURL,
			"rc.rcNumber":               data.RcNumber,
			"rc.rcDoc":                  rcURL,
			"updatedAt":                 time.Now().UTC(),
		},
	}

	updateRes, err := vehicleColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Failed to update vehicle data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Vehicle not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(vehicle.UpdateVehicleResDto{
		Status:  true,
		Message: "Vehicle updated successfully",
	})
}
