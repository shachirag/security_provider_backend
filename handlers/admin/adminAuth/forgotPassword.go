package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Forgot Password
// @Description Forgot Password
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.AdminForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} adminAuth.AdminResponseDto
// @Router /admin/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		otpColl   = database.GetCollection("otp")
		data      adminAuth.AdminForgotPasswordReqDto
		admin     entity.AdminEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = adminColl.FindOne(ctx, filter).Decode(&admin)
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

	otp := utils.Generate6DigitOtp()
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailForgotPasswordAdmin(smallEmail, admin.FirstName+" "+admin.LastName, otp)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.AdminResponseDto{
		Status:  true,
		Message: "Successfully send 6 digit OTP.",
	})
}
