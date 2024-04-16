package customerAuthentication

// import (
// 	"os"
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/customer/customerAuth"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils"
// 	"strings"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	jtoken "github.com/golang-jwt/jwt/v4"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary Verify OTP for social signup
// // @Description Verify the entered 6 digit OTP
// // @Tags customer authorization
// // @Accept application/json
// // @Param customer body customerAuth.SocialCustomerReqDto true "Verify 6 digit OTP and insert data into database"
// // @Produce json
// // @Success 200 {object} customerAuth.SocialCustomerResponseDto
// // @Router /customer/social-signup [post]
// func SocialSignupCustomer(c *fiber.Ctx) error {
// 	var (
// 		customerColl = database.GetCollection("customer")
// 		data         customerAuth.SocialCustomerReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	filter := bson.M{
// 		"email":     strings.ToLower(data.Email),
// 		"isDeleted": false,
// 	}

// 	exists, err := customerColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if exists > 0 {
// 		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: "email is already in use",
// 		})
// 	}

// 	smallEmail := strings.ToLower(data.Email)

// 	id := primitive.NewObjectID()

// 	customer := entity.CustomerEntity{
// 		Id:        id,
// 		Email:     smallEmail,
// 		Name:      data.Name,
// 		CreatedAt: time.Now().UTC(),
// 		UpdatedAt: time.Now().UTC(),
// 		IsDeleted: false,
// 	}

// 	if data.Type == "google" {
// 		customer.GoogleId = data.SocialId
// 	} else if data.Type == "apple" {
// 		customer.AppleId = data.SocialId
// 	} else {
// 		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: "Invalid social login type",
// 		})
// 	}

// 	customer.CustomerId, err = utils.CreateStripeUser(&customer)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Error creating stripe user: " + err.Error(),
// 		})
// 	}

// 	_, err = customerColl.InsertOne(ctx, customer)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: "Failed to insert user data: " + err.Error(),
// 		})
// 	}

// 	var hasPassword bool
// 	if customer.Password == "" {
// 		hasPassword = false
// 	} else {
// 		hasPassword = true
// 	}

// 	_secret := os.Getenv("JWT_SECRET_KEY")

// 	month := (time.Hour * 24) * 30
// 	claims := jtoken.MapClaims{
// 		"Id":    customer.Id,
// 		"email": smallEmail,
// 		"role":  "customer",
// 		"exp":   time.Now().Add(month * 6).Unix(),
// 	}

// 	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
// 	_token, err := token.SignedString([]byte(_secret))
// 	if err != nil {
// 		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
// 			Status:  false,
// 			Message: "Token is not valid" + err.Error(),
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(customerAuth.SocialCustomerResponseDto{
// 		Status:  true,
// 		Message: "success",
// 		Customer: customerAuth.CustomerResDto{
// 			Id:       customer.Id,
// 			Name:     customer.Name,
// 			Email:    smallEmail,
// 			Image:    customer.Image,
// 			GoogleId: customer.GoogleId,
// 			AppleId:  customer.AppleId,
// 			PhoneNumber: customerAuth.PhoneNumber{
// 				DialCode:    customer.PhoneNumber.DialCode,
// 				CountryCode: customer.PhoneNumber.CountryCode,
// 				Number:      customer.PhoneNumber.Number,
// 			},
// 			CustomerId:  customer.CustomerId,
// 			CreatedAt:   customer.CreatedAt,
// 			UpdatedAt:   customer.UpdatedAt,
// 			HasPassword: hasPassword,
// 		},
// 		Token: _token,
// 	})
// }
