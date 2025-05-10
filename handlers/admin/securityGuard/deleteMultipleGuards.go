package securityGuardHandler

import (
	"fmt"
	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary delete multiple guards
// @Tags admin securityGuard
// @Description change booking statusdelete multiple bookings
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body securityGuard.DeleteMultipleGuardsReqDto true "delete multiple guards"
// @Produce json
// @Success 200 {object} securityGuard.DeleteMultipleGuardsResDto
// @Router /admin/securityGuard/delete-multiple-guards [delete]
func DeleteMultipleGuards(c *fiber.Ctx) error {
	var (
		data securityGuard.DeleteMultipleGuardsReqDto
	)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	if len(data.GuardIds) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "No guard IDs provided",
		})
	}

	securityGuardColl := database.GetCollection("securityGuard")

	filter := bson.M{
		"_id": bson.M{"$in": data.GuardIds},
	}

	cursor, err := securityGuardColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to fetch guards: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var guards []entity.SecurityGuardEntity
	if err := cursor.All(ctx, &guards); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to decode guards: " + err.Error(),
		})
	}

	if _, err := securityGuardColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"isDeleted": true}}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to delete guards: " + err.Error(),
		})
	}

	for _, guard := range guards {
		if guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
			title := "Access Revoked"
			body := fmt.Sprintf("You have been removed from the Security Provider platform. Reason: %v. You will no longer be able to use our services.", data.DeleteReason)

			notifData := map[string]string{
				"type":   "guard-removed",
				"reason": data.DeleteReason,
			}

			utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, title, body, notifData, guard.Id)
		}
	}

	return c.Status(fiber.StatusOK).JSON(securityGuard.DeleteMultipleGuardsResDto{
		Status:  true,
		Message: "Security Guards deleted successfully",
	})
}
