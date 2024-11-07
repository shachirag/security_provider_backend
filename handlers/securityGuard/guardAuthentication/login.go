package guardAuthentication

import (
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
	"golang.org/x/crypto/bcrypt"
)

// @Summary send 6 digit otp for Login guard
// @Description send 6 digit otp for Login guard
// @Tags guard authorization
// @Accept application/json
// @Param guard body guardAuthorization.LoginGuardReqDto true "send 6 digit otp for Login guard"
// @Produce json
// @Success 200 {object} guardAuthorization.LoginGuardResDto
// @Router /guard/login [post]
func LoginGuard(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		otpColl           = database.GetCollection("otp")
		data              guardAuthorization.LoginGuardReqDto
		guard             entity.SecurityGuardEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.LoginGuardResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	email := strings.ToLower(data.Email)
	err = securityGuardColl.FindOne(ctx, bson.M{"email": email, "isDeleted": false}).Decode(&guard)
	if err != nil {

		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(guardAuthorization.LoginGuardResDto{
				Status:  false,
				Message: "Email does not exists",
			})
		}

		return c.Status(500).JSON(guardAuthorization.LoginGuardResDto{
			Status:  false,
			Message: "Internal server error while getting the guard: " + err.Error(),
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(guard.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(guardAuthorization.LoginGuardResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	otp := utils.Generate4DigitOtp()
	// otp := "1111"
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.LoginGuardResDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	// _, err = utils.SendEmailForGuardLogin(email, guard.FirstName+" "+guard.LastName, otp)
	// if err != nil {
	// 	return c.Status(500).JSON(guardAuthorization.LoginGuardResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + err.Error(),
	// 	})
	// }

	return c.Status(200).JSON(guardAuthorization.LoginGuardResDto{
		Status:  true,
		Message: "Successfully sent 6-digit OTP.",
	})
}
