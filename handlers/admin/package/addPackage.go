package packageHandlers

import (
	"context"
	"time"

	"security_provider_backend/database"
	packageDto "security_provider_backend/dto/admin/package"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary Add package
// @Tags admin package
// @Description Add package
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param provider body packageDto.AddPackageReqDto true "add fitnessCenter"
// @Produce json
// @Success 200 {object} packageDto.AddPackageResDto
// @Router /admin/packages/add-package [post]
func AddPackage(c *fiber.Ctx) error {

	var (
		packageColl = database.GetCollection("package")
		data        packageDto.AddPackageReqDto
		packageData entity.PackageEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(packageDto.AddPackageResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	id := primitive.NewObjectID()
	packageData = entity.PackageEntity{
		Id:             id,
		Name:           data.Name,
		GuardsAllotted: data.GuardsAllotted,
		TimeAllotted:   data.TimeAllotted,
		ArmedType: entity.ArmedType{
			SubType:  data.ArmedType.SubType,
			Price:    data.ArmedType.Price,
			OverTime: data.ArmedType.OverTime,
		},
		UnarmedType: entity.UnarmedType{
			SubType:  data.UnarmedType.SubType,
			Price:    data.UnarmedType.Price,
			OverTime: data.UnarmedType.OverTime,
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	_, err = packageColl.InsertOne(ctx, packageData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.AddPackageResDto{
			Status:  false,
			Message: "Failed to insert package data into MongoDB: " + err.Error(),
		})
	}

	packageRes := packageDto.AddPackageResDto{
		Status:  true,
		Message: "package added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(packageRes)
}
