package packageHandlers

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/package"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Delete package
// @Description Delete package
// @Tags admin package
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "package ID"
// @Produce json
// @Success 200 {object} packageDto.DeletePackageResDto
// @Router /admin/packages/delete-package/{id} [delete]
func DeletePackege(c *fiber.Ctx) error {

	var (
		packageColl = database.GetCollection("package")
	)

	packageID := c.Params("id")
	if packageID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(packageDto.DeletePackageResDto{
			Status:  false,
			Message: "package ID is missing in the request",
		})
	}

	objID, err := primitive.ObjectIDFromHex(packageID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(packageDto.DeletePackageResDto{
			Status:  false,
			Message: "Invalid package ID",
		})
	}

	filter := bson.M{"_id": objID}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	_, err = packageColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.DeletePackageResDto{
			Status:  false,
			Message: "Failed to fetch package data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(packageDto.DeletePackageResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
