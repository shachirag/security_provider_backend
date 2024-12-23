package customerAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	"security_provider_backend/entity"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Signup customer
// @Description SignupCustomer
// @Tags customer authorization
// @Param signup body customerAuth.CustomerReqDto true "send 6 digit otp to email for signup"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customer/signup [post]
func SignupCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customer")
		otpColl      = database.GetCollection("otp")
		data         customerAuth.CustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"email":     strings.ToLower(data.Email),
		"isDeleted": false,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	filter = bson.M{
		"phoneNumber.dialCode": data.DialCode,
		"phoneNumber.number":   data.PhoneNumber,
		"isDeleted":            false,
	}

	exists, err = customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "phone number with dial code is already in use",
		})
	}

	smallEmail := strings.ToLower(data.Email)

	// otp := utils.Generate4DigitOtp()
	otp := "1111"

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
			Message: "failed to store OTP in the database: " + err.Error(),
		})
	}

	// _, err = utils.SendEmailForCustomerSighnup(smallEmail, otp)
	// if err != nil {
	// 	return c.Status(500).JSON(customerAuth.CustomerResponseDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + err.Error(),
	// 	})
	// }

	return c.Status(fiber.StatusOK).JSON(customerAuth.CustomerResponseDto{
		Status:  true,
		Message: "OTP send successfully",
	})
}
