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
	jwt "github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Social Signup or Social Login customer
// @Description Social Signup or Social Login customer based on provided data
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SocialLoginCustomerReqDto true "Social Signup or Social Login customer"
// @Produce json
// @Success 200 {object} customerAuth.SocialSignupLoginResDto
// @Router /customer/social-login [post]
func SocialSignupLoginCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customer")
		data         customerAuth.SocialLoginCustomerReqDto
		customer     *entity.CustomerEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialSignupLoginResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	err = utils.ValidateSocialId(&data)
	if err != nil {
		return c.Status(400).JSON(customerAuth.SocialSignupLoginResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{}
	if data.Type == "apple" {
		filter = bson.M{"appleId": data.SocialId, "isDeleted": false}
	} else if data.Type == "google" {
		filter = bson.M{"googleId": data.SocialId, "isDeleted": false}
	} else {
		return c.Status(400).JSON(customerAuth.SocialSignupLoginResDto{
			Status:  false,
			Message: "Invalid social login type",
		})
	}

	var smallEmail string
	if data.Email != nil {
		smallEmail = strings.ToLower(*data.Email)
	}

	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		if data.Email != nil {
			filter = bson.M{"email": smallEmail, "isDeleted": false}
			err = customerColl.FindOne(ctx, filter).Decode(&customer)
			if err != nil {
				if err == mongo.ErrNoDocuments {
					// Perform social signup if user not found
					customer, err = socialSignup(&data)
					if err != nil {
						return c.Status(500).JSON(customerAuth.SocialSignupLoginResDto{
							Status:  false,
							Message: "Failed to perform social signup: " + err.Error(),
						})
					}
				} else {
					return c.Status(500).JSON(customerAuth.SocialSignupLoginResDto{
						Status:  false,
						Message: "Internal server error while getting the user: " + err.Error(),
					})
				}
			}

		} else {
			return c.Status(500).JSON(customerAuth.SocialSignupLoginResDto{
				Status:  false,
				Message: "Customer not found",
			})
		}
	}

	if customer != nil {
		update := bson.M{}
		isUpdate := false
		if customer.Email == "" && smallEmail != "" {
			update["email"] = data.Email
			isUpdate = true
		}
		if customer.AppleId == "" && data.Type == "apple" {
			update["appleId"] = data.SocialId
			isUpdate = true
		}
		if customer.GoogleId == "" && data.Type == "google" {
			update["googleId"] = data.SocialId
			isUpdate = true
		}

		if data.DeviceInfo.Token != "" {
			update["deviceInfo"] = bson.M{
				"token": data.DeviceInfo.Token,
				"type":  data.DeviceInfo.Type,
			}
			isUpdate = true
		}

		if isUpdate {
			_, err = customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{"$set": update})
			if err != nil {
				return c.Status(500).JSON(customerAuth.SocialSignupLoginResDto{
					Status:  false,
					Message: "Error updating data: " + err.Error(),
				})
			}
		}
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}

	token, err := generateJWTToken(customer, smallEmail)
	if err != nil {
		return c.Status(400).JSON(customerAuth.SocialSignupLoginResDto{
			Status:  false,
			Message: "Failed to generate JWT token: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.SocialSignupLoginResDto{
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
		Token: token,
	})
}

func socialSignup(data *customerAuth.SocialLoginCustomerReqDto) (*entity.CustomerEntity, error) {
	customerColl := database.GetCollection("customer")

	var smallEmail string
	if data.Email != nil {
		smallEmail = strings.ToLower(*data.Email)
	}

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	if exists > 0 {
		return nil, fiber.ErrBadRequest
	}

	id := primitive.NewObjectID()

	customer := &entity.CustomerEntity{
		Id:    id,
		Email: smallEmail,
		Name:  data.Name,
		DeviceInfo: entity.DeviceInfo{
			Token: data.DeviceInfo.Token,
			Type:  data.DeviceInfo.Type,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		IsDeleted: false,
	}

	if data.Type == "google" {
		customer.GoogleId = data.SocialId
	} else if data.Type == "apple" {
		customer.AppleId = data.SocialId
	} else {
		return nil, fiber.ErrBadRequest
	}

	customer.CustomerId, err = utils.CreateStripeUser(customer)
	if err != nil {
		return nil, err
	}

	getStreamId, getStreamToken, err := getStreamChatHandler.CreateGetStreamUser(id, customer.Name, "", customer.GetStreamInfo.StreamId, customer.GetStreamInfo.StreamToken, "user")
	if err != nil {
		return nil, err
	}

	if getStreamId == nil && getStreamToken == nil {
		return nil, err
	}

	customer.GetStreamInfo.StreamId = *getStreamId
	customer.GetStreamInfo.StreamToken = *getStreamToken

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return nil, err
	}

	return customer, nil
}

func generateJWTToken(customer *entity.CustomerEntity, email string) (string, error) {
	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jwt.MapClaims{
		"Id":    customer.Id,
		"email": email,
		"role":  "customer",
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(_secret))
}
