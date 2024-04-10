package guardAuthentication

import (
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	guardMiddleware "security_provider_backend/dto/securityGuard/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change guard Password
// @Description change guard Password
// @Tags guard authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guard body guardAuthorization.ChangeGuardPasswordReqDto true "Change password of Guard"
// @Produce json
// @Success 200 {object} guardAuthorization.ChangeGuardPasswordResDto
// @Router /guard/profile/change-password [put]
func ChangeGuardPassword(c *fiber.Ctx) error {

	var (
		guardColl = database.GetCollection("securityGuard")
		data        guardAuthorization.ChangeGuardPasswordReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	guardData := guardMiddleware.GetGuardMiddlewareData(c)

	filter := bson.M{"_id": guardData.GuardId}

	result := guardColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardAuthorization.ChangeGuardPasswordResDto{
				Status:  false,
				Message: "guard not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Error by finding guard ",
		})
	}

	var guard entity.SecurityGuardEntity
	err = result.Decode(&guard)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Failed to decode guard data: " + err.Error(),
		})
	}

	if data.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(guard.Password), []byte(data.CurrentPassword))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(guardAuthorization.ChangeGuardPasswordResDto{
				Status:  false,
				Message: "Current password is incorrect",
			})
		}
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := guardColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Failed to update guard password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(guardAuthorization.ChangeGuardPasswordResDto{
			Status:  false,
			Message: "Security Guard not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardAuthorization.ChangeGuardPasswordResDto{
		Status:  true,
		Message: "Security Guard password updated successfully",
	})
}
