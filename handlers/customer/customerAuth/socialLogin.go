package customerAuthentication

// import (
// 	"os"
// 	"security_provider_backend/database"
// 	"security_provider_backend/dto/customer/customerAuth"
// 	"security_provider_backend/entity"
// 	"security_provider_backend/utils"
// 	"strings"
// 	"time"

// 	jtoken "github.com/golang-jwt/jwt/v4"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary Social Login customer
// // @Description Social Login customer
// // @Tags customer authorization
// // @Accept application/json
// // @Param customer body customerAuth.SocialLoginCustomerReqDto true "login customer"
// // @Produce json
// // @Success 200 {object} customerAuth.SocialLoginCustomerResDto
// // @Router /customer/social-login [post]
// func SocialLoginCustomer(c *fiber.Ctx) error {

// 	var (
// 		customerColl = database.GetCollection("customer")
// 		data         customerAuth.SocialLoginCustomerReqDto
// 		customer     *entity.CustomerEntity
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	err = utils.ValidateSocialId(&data)
// 	if err != nil {
// 		return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	var filter = bson.M{}

// 	if data.Type == "apple" {
// 		filter = bson.M{"appleId": data.SocialId, "isDeleted": false}
// 	} else if data.Type == "google" {
// 		filter = bson.M{"googleId": data.SocialId, "isDeleted": false}
// 	} else {
// 		return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
// 			Status:  false,
// 			Message: "Invalid social login type",
// 		})
// 	}

// 	smallEmail := strings.ToLower(data.Email)

// 	err = customerColl.FindOne(ctx, filter).Decode(&customer)
// 	if err != nil {
// 		if data.Email != "" {
// 			filter = bson.M{"email": smallEmail, "isDeleted": false}
// 			err = customerColl.FindOne(ctx, filter).Decode(&customer)
// 			if err != nil {
// 				if err == mongo.ErrNoDocuments {
// 					return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
// 						Status:  false,
// 						Message: "email not found",
// 					})
// 				}
// 				return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
// 					Status:  false,
// 					Message: "Internal server error, while getting the user: " + err.Error(),
// 				})
// 			}

// 		} else {
// 			return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
// 				Status:  false,
// 				Message: "Customer not found",
// 			})
// 		}
// 	}

// 	if customer != nil {
// 		update := bson.M{}
// 		isUpdate := false
// 		if customer.Email == "" && smallEmail != "" {
// 			update["email"] = data.Email
// 			isUpdate = true
// 		}
// 		if customer.AppleId == "" && data.Type == "apple" {
// 			update["appleId"] = data.SocialId
// 			isUpdate = true
// 		}
// 		if customer.GoogleId == "" && data.Type == "google" {
// 			update["googleId"] = data.SocialId
// 			isUpdate = true
// 		}

// 		if isUpdate {
// 			_, err = customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{"$set": update})
// 			if err != nil {
// 				return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
// 					Status:  false,
// 					Message: "Error updating data: " + err.Error(),
// 				})
// 			}
// 		}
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
// 		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
// 			Status:  false,
// 			Message: "Token is not valid" + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
// 		Status:  true,
// 		Message: "Successfully logged in.",
// 		Customer: &customerAuth.CustomerResDto{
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
// 			CreatedAt:   customer.CreatedAt,
// 			UpdatedAt:   customer.UpdatedAt,
// 			HasPassword: hasPassword,
// 		},
// 		Token: _token,
// 	})
// }
