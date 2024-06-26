package guardAuthentication

import (
	"os"
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"security_provider_backend/entity"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify OTP for login
// @Description Verify the entered 6 digit OTP
// @Tags guard authorization
// @Accept application/json
// @Param guard body guardAuthorization.LoginVerifyOtpReqDto true "Verify 6 digit OTP and then login"
// @Produce json
// @Success 200 {object} guardAuthorization.LoginVerifyOtpResDto
// @Router /guard/verify-otp-for-login [post]
func VerifyOtpForLogin(c *fiber.Ctx) error {
	var (
		otpColl           = database.GetCollection("otp")
		securityGuardColl = database.GetCollection("securityGuard")
		data              guardAuthorization.LoginVerifyOtpReqDto
		otpData           entity.OtpEntity
		guard             entity.SecurityGuardEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling for empty entered OTP
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	email := strings.ToLower(data.Email)

	err = otpColl.FindOne(ctx, bson.M{"email": email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(guardAuthorization.LoginVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}
		return c.Status(500).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	err = securityGuardColl.FindOne(ctx, bson.M{"email": email, "isDeleted": false}).Decode(&guard)
	if err != nil {
		return c.Status(400).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Guard not found or internal server error: " + err.Error(),
		})
	}

	getStreamId, getStreamToken, err := getStreamChatHandler.CreateGetStreamUser(guard.Id, guard.FirstName+" "+guard.LastName, guard.GetStreamInfo.StreamId, guard.GetStreamInfo.StreamToken)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Failed to create GetStream admin: " + err.Error(),
		})
	}

	updateData := bson.M{
		"$set": bson.M{
			"deviceInfo.token":          data.DeviceInfo.Token,
			"deviceInfo.type":           data.DeviceInfo.Type,
			"getStreamInfo.streamId":    getStreamId,
			"getStreamInfo.streamToken": getStreamToken,
		},
	}

	_, err = securityGuardColl.UpdateOne(ctx, bson.M{"email": email, "isDeleted": false}, updateData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Failed to update device info into MongoDB: " + err.Error(),
		})
	}

	// create auth token
	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    guard.Id,
		"email": guard.Email,
		"role":  "guard",
		"exp":   time.Now().Add(month * 6).Unix(),
	}
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(guardAuthorization.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	responseData := guardAuthorization.LoginVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and successfully logged in",
		Data: guardAuthorization.GetGuardRes{
			Id:        guard.Id,
			FirstName: guard.FirstName,
			LastName:  guard.LastName,
			Email:     guard.Email,
			PhoneNumber: guardAuthorization.PhoneNumber{
				DialCode:    guard.PhoneNumber.DialCode,
				CountryCode: guard.PhoneNumber.CountryCode,
				Number:      guard.PhoneNumber.Number,
			},
			Image:     guard.Image,
			CreatedAt: guard.CreatedAt,
			UpdatedAt: guard.UpdatedAt,
		},
		Token: _token,
	}

	return c.Status(200).JSON(responseData)
}
