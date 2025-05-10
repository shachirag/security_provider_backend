package vechileHandler

import (
	"errors"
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

func UpdateVehicle(c *fiber.Ctx) error {

	var (
		ctx         = c.Context()
		vehicleColl = database.GetCollection("vehicle")
		vehicleData entity.VehicleEntity
		data        vehicle.UpdateVehicleReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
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
		fileName := fmt.Sprintf("rc/%v-doc%s", id.Hex(), rcFormFile.Filename)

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
		fileName := fmt.Sprintf("insurance/%v-doc%s", id.Hex(), insuranceFormFile.Filename)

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
			"car.image":                       imageURL,
			"car.year":                        data.Year,
			"car.make":                        data.Make,
			"car.assetNumber":                 data.AssetNumber,
			"car.vehicleIdentificationNumber": data.VehicleIdentificationNumber,
			"car.model":                       data.Model,
			"car.licensePlate":                data.LicensePlate,
			"insurance.policyNumber":          data.PolicyNumber,
			"insurance.insuranceDoc":          insuranceURL,
			"rc.rcDoc":                        rcURL,
			"updatedAt":                       time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := vehicleColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("Failed to update vehicle data into MongoDB: " + err.Error())
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("vehicle Not Found")
		}

		bookingVehicleFilter := bson.M{
			"guardVechileInformation.vehicles": bson.M{
				"$elemMatch": bson.M{
					"id": objVehicleID,
				},
			},
			"isDeleted": false,
		}

		bookingVehicleUpdate := bson.M{
			"$set": bson.M{
				"guardVechileInformation.vehicles.$.image":       imageURL,
				"guardVechileInformation.vehicles.$.assetNumber": data.AssetNumber,
				"guardVechileInformation.vehicles.$.name":        data.Model,
			},
		}

		_, err = database.GetCollection("booking").UpdateOne(sessCtx, bookingVehicleFilter, bookingVehicleUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, errors.New("Failed to update booking data into MongoDB: " + err.Error())
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.UpdateVehicleResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(vehicle.UpdateVehicleResDto{
		Status:  true,
		Message: "Vehicle updated successfully",
	})
}
