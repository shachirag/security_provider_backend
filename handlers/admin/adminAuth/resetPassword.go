package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Reset admin Password after OTP Verification
// @Description Reset admin password after OTP verification using the new password and confirm password
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.ResetPasswordAfterOtpReqDto true "Reset admin password after OTP verification"
// @Produce json
// @Success 200 {object} adminAuth.AdminResponseDto
// @Router /admin/reset-password [Put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		data         adminAuth.ResetPasswordAfterOtpReqDto
		admin     entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	err = adminColl.FindOne(ctx, bson.M{"email": smallEmail, "isDeleted": false}).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(adminAuth.AdminResponseDto{
				Status:  false,
				Message: "No admin found",
			})
		}

		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	_, err = adminColl.UpdateOne(ctx, bson.M{"_id": admin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.AdminResponseDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
