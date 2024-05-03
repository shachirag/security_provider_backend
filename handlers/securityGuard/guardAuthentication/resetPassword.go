package guardAuthentication

import (
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Reset guard Password after OTP Verification
// @Description Reset guard password after OTP verification using the new password and confirm password
// @Tags guard authorization
// @Accept application/json
// @Param guard body guardAuthorization.ResetPasswordAfterOtpReqDto true "Reset guard password after OTP verification"
// @Produce json
// @Success 200 {object} guardAuthorization.GuardResponseDto
// @Router /guard/reset-password [Put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		data         guardAuthorization.ResetPasswordAfterOtpReqDto
		guard        entity.CustomerEntity
	)
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	err = securityGuardColl.FindOne(ctx, bson.M{"email": smallEmail, "isDeleted": false}).Decode(&guard)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(guardAuthorization.GuardResponseDto{
				Status:  false,
				Message: "No guard found",
			})
		}

		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the guard: " + err.Error(),
		})
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	_, err = securityGuardColl.UpdateOne(ctx, bson.M{"_id": guard.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	return c.Status(200).JSON(guardAuthorization.GuardResponseDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
