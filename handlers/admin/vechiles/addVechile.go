package vechileHandler

import (
	"fmt"
	"time"

	"security_provider_backend/database"
	vehicle "security_provider_backend/dto/admin/vehicle"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Add vehicle
// @Tags admin vehicle
// @Description Add vehicle
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param provider formData vehicle.AddVehicleReqDto true "add vehicle"
// @Param vehicleImage formData file false "vehicleImage"
// @Param insurance formData file false "insurance"
// @Param rc formData file false "rc"
// @Produce json
// @Success 200 {object} vehicle.AddVehicleResDto
// @Router /admin/vehicle/add-vehicle [post]
func AddVehicle(c *fiber.Ctx) error {
	var (
		vehicleColl       = database.GetCollection("vehicle")
		data              vehicle.AddVehicleReqDto
		vehicleData       entity.VehicleEntity
		vehicleImageUrl   string
		rcImageUrl        string
		insuranceImageUrl string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	policyExistQuery := bson.M{"insurance.policyNumber": data.PolicyNumber}
	insuranceExist := vehicleColl.FindOne(ctx, policyExistQuery)
	if insuranceExist.Err() == nil {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: fmt.Sprintf("Ploicy number '%s' already exists", data.PolicyNumber),
		})
	}

	assetNumberExistQuery := bson.M{"car.assetNumber": data.AssetNumber}
	carExist := vehicleColl.FindOne(ctx, assetNumberExistQuery)
	if carExist.Err() == nil {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: fmt.Sprintf("Asset number '%s' already exists", data.AssetNumber),
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	vehicleImageImageFiles := form.File["vehicleImage"]
	if len(vehicleImageImageFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: "vehicle Image is required",
		})
	}

	for _, formFile := range vehicleImageImageFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload vehicleImageUrl to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("vehicle/%v-image-%s", id.Hex(), formFile.Filename)

		vehicleImage, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload vehicle to S3: " + err.Error(),
			})
		}

		vehicleImageUrl = vehicleImage
	}

	rcImageFiles := form.File["rc"]
	if len(rcImageFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: "Rc is required",
		})
	}

	for _, formFile := range rcImageFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload rc to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("rc/%v-doc-%s", id.Hex(), formFile.Filename)

		rcImage, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload rc to S3: " + err.Error(),
			})
		}

		rcImageUrl = rcImage
	}

	insuranceImageFiles := form.File["insurance"]
	if len(rcImageFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: "Insurance is required",
		})
	}

	for _, formFile := range insuranceImageFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload insurance to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("insurance/%v-doc-%s", id.Hex(), formFile.Filename)

		insuranceImage, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.AddVehicleResDto{
				Status:  false,
				Message: "Failed to upload insurance to S3: " + err.Error(),
			})
		}

		insuranceImageUrl = insuranceImage
	}

	vehicleData = entity.VehicleEntity{
		Id: primitive.NewObjectID(),
		Car: entity.Car{
			Image:                       vehicleImageUrl,
			Year:                        data.Year,
			Make:                        data.Make,
			VehicleIdentificationNumber: data.VehicleIdentificationNumber,
			AssetNumber:                 data.AssetNumber,
			Model:                       data.Model,
			LicensePlate:                data.LicensePlate,
		},
		IsAvailable: true,
		Insurance: entity.Insurance{
			PolicyNumber: data.PolicyNumber,
			InsuranceDoc: insuranceImageUrl,
		},
		Rc: entity.Rc{
			RcDoc: rcImageUrl,
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	_, err = vehicleColl.InsertOne(ctx, vehicleData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.AddVehicleResDto{
			Status:  false,
			Message: "Failed to insert Vehicle data into MongoDB: " + err.Error(),
		})
	}

	fitnessRes := vehicle.AddVehicleResDto{
		Status:  true,
		Message: "Vehicle added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
