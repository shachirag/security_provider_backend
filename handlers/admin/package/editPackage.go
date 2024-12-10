package packageHandlers

import (
	"time"

	"security_provider_backend/database"
	packageDto "security_provider_backend/dto/admin/package"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary update package
// @Tags admin package
// @Description update package
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param provider body packageDto.EditPackageReqDto true "add fitnessCenter"
// @Param id path string true "security guard ID"
// @Produce json
// @Success 200 {object} packageDto.EditPackageResDto
// @Router /admin/packages/update-package/{id} [put]
func UpdatePackage(c *fiber.Ctx) error {
	var (
		packageColl = database.GetCollection("package")
		data        packageDto.EditPackageReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(packageDto.EditPackageResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	packageID := c.Params("id")

	objpackageID, err := primitive.ObjectIDFromHex(packageID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(packageDto.EditPackageResDto{
			Status:  false,
			Message: "Invalid package ID format",
		})
	}

	updateFields := bson.M{
		"name":                 data.Name,
		"guardsAllotted":       data.GuardsAllotted,
		"timeAllotted":         data.TimeAllotted,
		"armedType.subType":    data.ArmedType.SubType,
		"armedType.price":      data.ArmedType.Price,
		"armedType.overTime":   data.ArmedType.OverTime,
		"unarmedType.subType":  data.UnarmedType.SubType,
		"unarmedType.price":    data.UnarmedType.Price,
		"unarmedType.overTime": data.UnarmedType.OverTime,
		"updatedAt":            time.Now().UTC(),
	}

	update := bson.M{"$set": updateFields}

	filter := bson.M{"_id": objpackageID}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.EditPackageResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err = packageColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, err
		}

		// bookingFilter := bson.M{
		// 	"type":   "Entourage",
		// 	"status": "pending",
		// }

		// bookingUpdate := bson.M{
		// 	"$set": bson.M{},
		// }

		// _, err = database.GetCollection("booking").UpdateMany(sessCtx, bookingFilter, bookingUpdate)
		// if err != nil && err != mongo.ErrNoDocuments {
		// 	return nil, err
		// }

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.EditPackageResDto{
			Status:  false,
			Message: "Failed to end session" + err.Error(),
		})
	}

	fitnessRes := packageDto.EditPackageResDto{
		Status:  true,
		Message: "Package updated successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
