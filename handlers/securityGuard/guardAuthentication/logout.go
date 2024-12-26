package guardAuthentication

import (
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary logout guard
// @Description logout guard
// @Tags guard authorization
// @Accept json
// @Param id query string true "securityGuard ID"
// @Produce json
// @Success 200 {object} guardAuthorization.LogoutGuardResDto
// @Router /guard/logout [put]
func LogutGuard(c *fiber.Ctx) error {

	var (
		guardColl = database.GetCollection("securityGuard")
	)

	guardId := c.Query("id", "")

	guardObjId, err := primitive.ObjectIDFromHex(guardId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.LogoutGuardResDto{
			Status:  false,
			Message: "Failed to convert objectId: " + err.Error(),
		})
	}

	filter := bson.M{"_id": guardObjId}

	update := bson.M{
		"$set": bson.M{
			"deviceInfo.token": "",
			"deviceInfo.type":  "",
			"updatedAt":        time.Now().UTC(),
		},
	}

	updateRes, err := guardColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.LogoutGuardResDto{
			Status:  false,
			Message: "Failed to update guard data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(guardAuthorization.LogoutGuardResDto{
			Status:  false,
			Message: "Security Guard not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardAuthorization.LogoutGuardResDto{
		Status:  true,
		Message: "Logout Successfully",
	})
}
