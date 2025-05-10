package securityGuardHandler

import (
	"fmt"
	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
	var data securityGuard.DeleteMultipleGuardsReqDto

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

	ctx := c.Context()

	// Step 1: Check for guards with ongoing bookings
	bookingColl := database.GetCollection("booking")
	ongoingFilter := bson.M{
		"status":    "ongoing",
		"guardId":   bson.M{"$in": data.GuardIds},
		"isDeleted": false,
	}
	cursor, err := bookingColl.Find(ctx, ongoingFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to check ongoing bookings: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	// Collect guard IDs with ongoing bookings
	var ongoingBookings []entity.BookingEntity
	if err := cursor.All(ctx, &ongoingBookings); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	ongoingGuardIds := map[primitive.ObjectID]bool{}

	// for _, booking := range ongoingBookings {
	// 	if booking.GuardVechileInformation != nil {
	// 		for _, guard := range *booking.GuardVechileInformation {
	// 			if guard.GuardId != primitive.NilObjectID {
	// 				ongoingGuardIds[guard.GuardId] = true
	// 			}
	// 		}
	// 	}
	// }

	guardColl := database.GetCollection("securityGuard")
	filter := bson.M{"_id": bson.M{"$in": data.GuardIds}}
	cursor, err = guardColl.Find(ctx, filter)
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

	var restrictedGuards []string
	var deletableGuardIds []primitive.ObjectID

	for _, guard := range guards {
		if ongoingGuardIds[guard.Id] {
			restrictedGuards = append(restrictedGuards, guard.FirstName+" "+guard.LastName)
		} else {
			deletableGuardIds = append(deletableGuardIds, guard.Id)
		}
	}

	if len(restrictedGuards) > 0 {
		names := JoinCommaSeparated(restrictedGuards)
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.DeleteMultipleGuardsResDto{
			Status:  false,
			Message: fmt.Sprintf("You cannot delete these guards as they have ongoing bookings: %s", names),
		})
	}

	// Step 3: Soft-delete allowed guards
	if len(deletableGuardIds) > 0 {
		updateFilter := bson.M{"_id": bson.M{"$in": deletableGuardIds}}
		if _, err := guardColl.UpdateMany(ctx, updateFilter, bson.M{"$set": bson.M{"isDeleted": true}}); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.DeleteMultipleGuardsResDto{
				Status:  false,
				Message: "Failed to delete guards: " + err.Error(),
			})
		}

		// Send notifications to deleted guards
		for _, guard := range guards {
			if contains(deletableGuardIds, guard.Id) && guard.DeviceInfo.Token != "" && guard.DeviceInfo.Type != "" {
				title := "Access Revoked"
				body := fmt.Sprintf("You have been removed from the Security Provider platform. Reason: %v. You will no longer be able to use our services.", data.DeleteReason)

				notifData := map[string]string{
					"type":   "guard-removed",
					"reason": data.DeleteReason,
				}

				utils.SendNotificationToUser(guard.DeviceInfo.Token, guard.DeviceInfo.Type, title, body, notifData, guard.Id)
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(securityGuard.DeleteMultipleGuardsResDto{
		Status:  true,
		Message: "Security Guards deleted successfully",
	})
}

func contains(ids []primitive.ObjectID, target primitive.ObjectID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

// utils/utils.go
func JoinCommaSeparated(names []string) string {
	return strings.Join(names, ", ")
}
