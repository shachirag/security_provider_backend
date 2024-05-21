package guardAuthentication

import (
	"context"
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

// @Summary Forgot Password
// @Description Forgot Password
// @Tags guard authorization
// @Accept application/json
// @Param guard body guardAuthorization.GuardForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} guardAuthorization.GuardResponseDto
// @Router /guard/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		otpColl           = database.GetCollection("otp")
		data              guardAuthorization.GuardForgotPasswordReqDto
		securityGuard     entity.SecurityGuardEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = securityGuardColl.FindOne(ctx, filter).Decode(&securityGuard)
	if err != nil {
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

	otp := utils.Generate4DigitOtp()
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailGuardResetPassword(smallEmail, securityGuard.FirstName+" "+securityGuard.LastName, otp)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(guardAuthorization.GuardResponseDto{
		Status:  true,
		Message: "Successfully send 6 digit OTP.",
	})
}
