package stripedetailsHandler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"security_provider_backend/database"
	customerAuth "security_provider_backend/dto/customer/customerAuth"
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CheckCard(c *fiber.Ctx) error {
	var (
		request     stripeDetailsDto.CheckCardDetailsReq
		setupIntent stripeDetailsDto.SetupIntentDetails
	)
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  false,
			Message: "Parsing error,: " + err.Error(),
		})
	}
	userDetails, err := GetUserDetailsByID(request.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  false,
			Message: "failed to get user data" + err.Error(),
		})
	}
	fmt.Println("Default Card Expiry:", userDetails.DefaultCard.ExpiryMonth, userDetails.DefaultCard.ExpiryYear)
	fmt.Println("Is Card Expired:", IsCardExpired(userDetails.DefaultCard.ExpiryMonth, userDetails.DefaultCard.ExpiryYear))

	if userDetails.DefaultCard != nil && !IsCardExpired(userDetails.DefaultCard.ExpiryMonth, userDetails.DefaultCard.ExpiryYear) {
		setupIntent.CardStatus = "cardAlreadyAdded"
		fmt.Println("40")
		return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  true,
			Message: "Card already exist",
		})
	} else {
		fmt.Println("47")
		paymentmethodlist, methodIDs, err := ListPaymentMethods(userDetails.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
				Status:  false,
				Message: "failed to get card data" + err.Error(),
			})
		}
		var methodID string
		var methodExpiryMonth int32
		var methodExpiryYear int32
		for i, ele := range paymentmethodlist {
			if !IsCardExpired(int32(ele.ExpMonth), int32(ele.ExpYear)) {
				methodExpiryMonth = int32(ele.ExpMonth)
				methodExpiryYear = int32(ele.ExpYear)
				methodID = methodIDs[i]
				break
			}
		}

		if methodID != "" {
			err = UpdateCustomerSetDefaultCard(userDetails.CustomerId, methodID)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
					Status:  false,
					Message: "failed to set card as deault" + err.Error(),
				})
			}
			err = AddDefaultCardIndb(request.UserId, methodID, methodExpiryMonth, methodExpiryYear)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
					Status:  false,
					Message: "failed to add card in db" + err.Error(),
				})
			}
			return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
				Status:  true,
				Message: "Card already exist",
			})
		}

		setupIntent.CardStatus = "cardNotAdded"

		clientSecret, ephemeralKey, err := CreateSetupIntent(userDetails.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
				Status:  false,
				Message: "failed to create setup intent" + err.Error(),
			})
		}
		setupIntent.Ephemeralkey = ephemeralKey
		setupIntent.ClientSecret = clientSecret
		setupIntent.CustomerId = userDetails.CustomerId

	}

	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
		Status:   true,
		Message:  "Setup intent created successfully",
		Response: setupIntent,
	})
}

func GetUserDetailsByID(userId primitive.ObjectID) (*customerAuth.UserDto, error) {
	collection := database.GetCollection("customer")
	filter := bson.M{"_id": userId}

	var user entity.CustomerEntity
	err := collection.FindOne(context.Background(), filter).Decode(&user)
	if err != nil {
		return nil, errors.New("failed to fetch user details")
	}
	if user.DefaultCard != nil {
		fmt.Println(user.DefaultCard.ExpiryYear)
		fmt.Println(user.DefaultCard.ExpiryMonth)
		fmt.Println(user.DefaultCard.Id)
	}
	userRes := customerAuth.ConvertUserEntityIntoUserDto(user)
	return &userRes, nil
}

// func IsCardExpired(expiryMonth int32, expiryYear int32) bool {
// 	currentTime := time.Now().UTC()
// 	currentYear := int32(currentTime.Year())
// 	if expiryYear > currentYear {
// 		return false
// 	} else if expiryYear < currentYear {
// 		return true
// 	} else {
// 		currentMonth := int32(currentTime.Month()) + 1
// 		if expiryMonth > currentMonth {
// 			return false
// 		} else {
// 			return true
// 		}
// 	}

// }

func IsCardExpired(expiryMonth int32, expiryYear int32) bool {
    currentYear, currentMonth, _ := time.Now().Date()
    
    if int(expiryYear) < currentYear {
        return true
    }
    if int(expiryYear) == currentYear && int(expiryMonth) < int(currentMonth) {
        return true
    }
    return false
}