package securityGuardHandler

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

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
// @Param reason query string true "delete reason"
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

	reason := c.Query("reason")
	if reason == "" {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "You must provide a reason to proceed with deletion.",
		})
	}

	objID, err := primitive.ObjectIDFromHex(securityGuardID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	filter := bson.M{"_id": objID}

	var guardEntity entity.SecurityGuardEntity
	err = database.GetCollection("securityGuard").FindOne(ctx, filter).Decode(&guardEntity)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "failed to get security guard",
		})
	}

	var bookings []entity.BookingEntity
	var bookingFilter = bson.M{
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": objID,
			},
		},
		"status":    "approved",
		"isDeleted": false,
	}

	cursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "failed to fetch bookings",
		})
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &bookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "failed to decode bookings",
		})
	}

	if len(bookings) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteSecurityGuardResDto{
			Status:  false,
			Message: "Cannot delete security guard because there are bookings associated with them",
		})
	}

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

	title := "Access Revoked"
	body := fmt.Sprintf("You have been removed from the Security Provider platform. Reason: %v. You will no longer be able to use our services.", reason)

	notifData := map[string]string{
		"type":   "guard-removed",
		"reason": reason,
	}

	utils.SendNotificationToUser(guardEntity.DeviceInfo.Token, guardEntity.DeviceInfo.Type, title, body, notifData, guardEntity.Id)

	return c.Status(fiber.StatusOK).JSON(securityGuard.DeleteSecurityGuardResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
