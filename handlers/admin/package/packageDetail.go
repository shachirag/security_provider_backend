package packageHandlers

import (
	"security_provider_backend/database"
	packageDto "security_provider_backend/dto/admin/package"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get packege by ID
// @Tags admin packege
// @Description Get packege by ID
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "packege ID"
// @Produce json
// @Success 200 {object} packageDto.GetPackageRes
// @Router /admin/packages/get-packege/{id} [get]
func GetPackegeByID(c *fiber.Ctx) error {
	var (
		packageColl = database.GetCollection("package")
	)

	idParam := c.Params("id")
	packegeID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(packageDto.GetPackageRes{
			Status:  false,
			Message: "Invalid package ID",
		})
	}

	filter := bson.M{"_id": packegeID}

	var packageData entity.PackageEntity
	err = packageColl.FindOne(ctx, filter).Decode(&packageData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.GetPackageRes{
			Status:  false,
			Message: "Failed to fetch package data: " + err.Error(),
		})
	}

	packegeRes := packageDto.GetPackageRes{
		Status:  true,
		Message: "Data fetched successfully",
		Data: packageDto.PackageResponse{
			Id:             packageData.Id,
			Name:           packageData.Name,
			TimeAllotted:   packageData.TimeAllotted,
			GuardsAllotted: packageData.GuardsAllotted,
			ArmedType: packageDto.ArmedType{
				SubType:  packageData.ArmedType.SubType,
				Price:    packageData.ArmedType.Price,
				OverTime: packageData.ArmedType.OverTime,
			},
			UnarmedType: packageDto.UnarmedType{
				SubType:  packageData.UnarmedType.SubType,
				Price:    packageData.UnarmedType.Price,
				OverTime: packageData.UnarmedType.OverTime,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(packegeRes)
}
