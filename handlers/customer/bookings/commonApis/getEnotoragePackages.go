package commonApis

import (
	"security_provider_backend/database"
	commonApis "security_provider_backend/dto/customer/bookings/commonApis"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch entourage packages
// @Description Fetch entourage packages
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} commonApis.EntouragePackagesResDto
// @Router /get-entourage-packages [get]
func FetchEntouragePackages(c *fiber.Ctx) error {

	packageColl := database.GetCollection("package")

	filter := bson.M{
		"isDeleted": false,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := packageColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EntouragePackagesResDto{
			Status:  false,
			Message: "Failed to fetch packages data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var packageData []commonApis.EntouragePackages

	for cursor.Next(ctx) {
		var packageRecord entity.PackageEntity
		if err := cursor.Decode(&packageRecord); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EntouragePackagesResDto{
				Status:  false,
				Message: "Failed to decode packages data: " + err.Error(),
			})
		}

		packageData = append(packageData, commonApis.EntouragePackages{
			Id:             packageRecord.Id,
			Name:           packageRecord.Name,
			GuardsAllotted: packageRecord.GuardsAllotted,
			TimeAllotted:   packageRecord.TimeAllotted,
			ArmedType: commonApis.ArmedType{
				SubType:  packageRecord.ArmedType.SubType,
				OverTime: packageRecord.ArmedType.OverTime,
				Price:    packageRecord.ArmedType.Price,
			},
			UnarmedType: commonApis.UnarmedType{
				SubType:  packageRecord.UnarmedType.SubType,
				OverTime: packageRecord.UnarmedType.OverTime,
				Price:    packageRecord.UnarmedType.Price,
			},
		})
	}

	if len(packageData) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.EntouragePackagesResDto{
			Status:  false,
			Message: "No packages found.",
			Data:    []commonApis.EntouragePackages{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.EntouragePackagesResDto{
		Status:  true,
		Message: "Successfully fetched packages",
		Data:    packageData,
	})
}
