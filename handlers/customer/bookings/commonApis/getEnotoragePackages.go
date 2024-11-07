package commonApis

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/commonApis"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch entourage packages
// @Description Fetch entourage packages
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} commonApis.EntouragePackagesResDto
// @Router /get-entourage-packages [get]
func FetchEntouragePackages(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var entouragePackagesEntity entity.EntouragePackageMiscEntity
	entouragePackagesFilter := bson.M{"_id": "entouragePackages"}

	err := miscColl.FindOne(ctx, entouragePackagesFilter).Decode(&entouragePackagesEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.EntouragePackagesResDto{
				Status:  false,
				Message: "No entouragePackages found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EntouragePackagesResDto{
			Status:  false,
			Message: "Failed to fetch entouragePackages data: " + err.Error(),
		})
	}

	var entouragePackages []commonApis.EntouragePackages
	for _, entouragePackage := range entouragePackagesEntity.EntouragePackages {
		entouragePackages = append(entouragePackages, commonApis.EntouragePackages{
			Name:                  entouragePackage.Name,
			GuardsAssigned:        entouragePackage.GuardsAssigned,
			AllotedTimeInHrs:      entouragePackage.AllotedTimeInHrs,
			OvertimeChargesPerHrs: entouragePackage.OvertimeChargesPerHrs,
			PackageCharge:         entouragePackage.PackageCharge,
		})
	}

	response := commonApis.EntouragePackagesResDto{
		Status:  true,
		Message: "Entourage Packages fetched successfully",
		Data:    entouragePackages,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
