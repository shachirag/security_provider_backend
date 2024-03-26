package securityGuardHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/securityGuard"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Delete security guard
// @Description Delete security guard
// @Tags admin securityGuard
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "security guard ID"
// @Produce json
// @Success 200 {object} securityGuard.DeleteSecurityGuardResDto
// @Router /admin/securityGuard/delete-security-guard/{id} [delete]
func DeleteSecurityGuard(c *fiber.Ctx) error {

	var (
		securityGuardColl = database.GetCollection("securityGuard")
	)

	securityGuardID := c.Params("id")
	if securityGuardID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "securityGuard ID is missing in the request",
		})
	}

	objID, err := primitive.ObjectIDFromHex(securityGuardID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "Invalid expertise ID",
		})
	}

	filter := bson.M{"_id": objID}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	_, err = securityGuardColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "Failed to fetch security guard data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(securityGuard.DeleteSecurityGuardResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
