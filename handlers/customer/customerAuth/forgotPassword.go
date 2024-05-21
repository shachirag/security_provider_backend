package customerAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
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
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.CustomerForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customer/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customer")
		otpColl      = database.GetCollection("otp")
		data         customerAuth.CustomerForgotPasswordReqDto
		customer     entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "No customer found",
			})
		}

		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the customer: " + err.Error(),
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
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	_, err = utils.SendEmailCustomerResetPassword(smallEmail, customer.Name, otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.CustomerResponseDto{
		Status:  true,
		Message: "Successfully send 6 digit OTP.",
	})
}
