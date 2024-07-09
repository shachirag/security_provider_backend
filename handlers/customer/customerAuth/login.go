package customerAuthentication

import (
	"context"
	"os"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	"security_provider_backend/entity"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Login customer
// @Description Login customer
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.LoginCustomerReqDto true "login customer"
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customer/login [post]
func LoginCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customer")
		data         customerAuth.LoginCustomerReqDto
		customer     entity.CustomerEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"email": smallEmail, "isDeleted": false}

	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if (customer.GoogleId != "" || customer.AppleId != "") && customer.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "You have previously logged in using a social ID. Please use the respective social ID for login.",
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}

	updateData := bson.M{
		"$set": bson.M{
			"deviceInfo.token": data.DeviceInfo.Token,
			"deviceInfo.type":  data.DeviceInfo.Type,
		},
	}

	_, err = customerColl.UpdateOne(ctx, bson.M{"email": smallEmail}, updateData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Failed to update device info into MongoDB: " + err.Error(),
		})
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

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:  true,
		Message: "Successfully logged in.",
		Customer: &customerAuth.CustomerResDto{
			Id:       customer.Id,
			Name:     customer.Name,
			Email:    smallEmail,
			Image:    customer.Image,
			GoogleId: customer.GoogleId,
			AppleId:  customer.AppleId,
			PhoneNumber: customerAuth.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
			CustomerId:  customer.CustomerId,
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
			HasPassword: hasPassword,
			GetStreamInfo: customerAuth.GetStreamInfo{
				StreamToken: customer.GetStreamInfo.StreamToken,
				StreamId:    customer.GetStreamInfo.StreamId,
			},
		},
		Token: _token,
	})
}
