package guardAuthentication

import (
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"security_provider_backend/entity"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify guardAuthorization OTP
// @Description Verify the entered 6 digit OTP
// @Tags guardAuthorization authorization
// @Accept application/json
// @Param guardAuthorization body guardAuthorization.VerifyOtpReqDto true "Verify 6 digit OTP"
// @Produce json
// @Success 200 {object} guardAuthorization.GuardResponseDto
// @Router /guardAuthorization/verify-otp [post]
func VerifyOtp(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    guardAuthorization.VerifyOtpReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	smallEmail := strings.ToLower(data.Email)

	err = otpColl.FindOne(ctx, bson.M{"email": smallEmail}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(guardAuthorization.GuardResponseDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the guard: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(guardAuthorization.GuardResponseDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	return c.Status(200).JSON(guardAuthorization.GuardResponseDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
