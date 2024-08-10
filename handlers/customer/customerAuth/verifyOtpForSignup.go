package customerAuthentication

import (
	"os"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// @Router /customer/verify-otp-for-signup [post]
func VerifyOtpForSignup(c *fiber.Ctx) error {

	var (
		otpColl      = database.GetCollection("otp")
		customerColl = database.GetCollection("customer")
		data         customerAuth.SignupVerifyOtpReqDto
		otpData      entity.OtpEntity
		customer     entity.CustomerEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	smallEmail := strings.ToLower(data.Email)

	otpFilter := bson.M{"email": smallEmail}

	err = otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	filter := bson.M{
		"email":     strings.ToLower(data.Email),
		"isDeleted": false,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	id := primitive.NewObjectID()

	customer = entity.CustomerEntity{
		Id:    id,
		Name:  data.Name,
		Email: smallEmail,
		PhoneNumber: entity.PhoneNumber{
			DialCode:    data.DialCode,
			Number:      data.PhoneNumber,
			CountryCode: data.CountryCode,
		},
		DeviceInfo: entity.DeviceInfo{
			Token: data.DeviceInfo.Token,
			Type:  data.DeviceInfo.Type,
		},
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		IsDeleted: false,
	}

	customer.CustomerId, err = utils.CreateStripeUser(&customer)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Error creating stripe user: " + err.Error(),
		})
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	getStreamId, getStreamToken, err := getStreamChatHandler.CreateGetStreamUser(id, customer.Name, "", customer.GetStreamInfo.StreamId, customer.GetStreamInfo.StreamToken, "user")
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to create GetStream user: " + err.Error(),
		})
	}

	updateData := bson.M{
		"$set": bson.M{
			"getStreamInfo.streamId":    getStreamId,
			"getStreamInfo.streamToken": getStreamToken,
		},
	}

	_, err = customerColl.UpdateOne(ctx, filter, updateData)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to update user data: " + err.Error(),
		})
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"Id":    customer.Id,
		"email": smallEmail,
		"role":  "customer",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and user data inserted",
		Token:   _token,
		Customer: customerAuth.CustomerResDto{
			Id:         customer.Id,
			Name:       customer.Name,
			Email:      smallEmail,
			Image:      customer.Image,
			CustomerId: customer.CustomerId,
			PhoneNumber: customerAuth.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
			GetStreamInfo: customerAuth.GetStreamInfo{
				StreamToken: *getStreamToken,
				StreamId:    *getStreamId,
			},
			GoogleId:    customer.GoogleId,
			AppleId:     customer.AppleId,
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
			HasPassword: hasPassword,
		},
	})
}
