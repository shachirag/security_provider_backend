package stripedetailsHandler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"security_provider_backend/database"
	stripeDetailsDto "security_provider_backend/dto/user/stripeHandler"
	userDto "security_provider_backend/dto/user/user"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go"

	// stripego "github.com/stripe/stripe-go/v72"
	stripe76 "github.com/stripe/stripe-go/v76"

	"github.com/stripe/stripe-go/customer"
	"github.com/stripe/stripe-go/paymentmethod"
	"github.com/stripe/stripe-go/v76/ephemeralkey"
	"github.com/stripe/stripe-go/v76/setupintent"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CheckCard(c *fiber.Ctx) error {
	var (
		request     stripeDetailsDto.CardDetailsReq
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
	if userDetails.DefaultCard != nil && !IsCardExpired(userDetails.DefaultCard.ExpiryMonth, userDetails.DefaultCard.ExpiryYear) {
		setupIntent.CardStatus = "cardAlreadyAdded"
		return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  true,
			Message: "Card already exist",
		})
	} else {
		paymentmethodlist, methodIDs, err := ListPaymentMethods(request.CustomerId)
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
			err = UpdateCustomerSetDefaultCard(request.CustomerId, methodID)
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

		clientSecret, ephemeralKey, err := CreateSetupIntent(request.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
				Status:  false,
				Message: "failed to create setup intent" + err.Error(),
			})
		}
		setupIntent.Ephemeralkey = ephemeralKey
		setupIntent.ClientSecret = clientSecret

	}

	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
		Status:   true,
		Message:  "Setup intent created successfully",
		Response: setupIntent,
	})
}

func GetUserDetailsByID(userId primitive.ObjectID) (*userDto.UserDto, error) {
	collection := database.GetCollection("users")
	filter := bson.M{"_id": userId, "isDeleted": false}

	var user entity.CustomerEntity 
	err := collection.FindOne(context.Background(), filter).Decode(&user)
	if err != nil {
		return nil, errors.New("failed to fetch user details")
	}

	userRes := userDto.ConvertUserEntityIntoUserDto(user)
	return &userRes, nil
}

func CreateSetupIntent(customerId string) (string, string, error) {
	SET_STRIPE_SECRET_KEY := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return "", "", errors.New(SET_STRIPE_SECRET_KEY)
	}
	stripe76.Key = secretKey

	params := &stripe76.SetupIntentParams{
		Customer: &customerId,
		// PaymentMethodTypes: []*string{stripe76.String("card")},
		AutomaticPaymentMethods: &stripe76.SetupIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},

		// PaymentMethod:      stripe.String(defaultPaymentMethodID),
		// Confirm: stripe.Bool(true),
		// automatic_payment_methods:,
	}
	result, err := setupintent.New(params)
	if err != nil {
		return "", "", errors.New("Error while creating setupIntent")
	}

	ephemeralKeyParams := stripe76.EphemeralKeyParams{
		Customer:      &customerId,
		StripeVersion: stripe76.String("2022-11-15"),
	}
	ephemeralKey, err := ephemeralkey.New(&ephemeralKeyParams)
	if err != nil {
		return "", "", err
	}
	return result.ClientSecret, ephemeralKey.Secret, nil
}

// =========================================================

func AddCardAsDefault(c *fiber.Ctx) error {
	var request stripeDetailsDto.SetCardDefaultReq
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.SetCardDefaultRes{
			Status:  false,
			Message: "Parsing error,: " + err.Error(),
		})
	}
	err = UpdateCustomerSetDefaultCard(request.CustomerId, request.CardID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.SetCardDefaultRes{
			Status:  false,
			Message: "failed to set  card as default" + err.Error(),
		})
	}
	err = AddDefaultCardIndb(request.UserId, request.CardID, request.CardExpiryMonth, request.CardExpiryYear)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.SetCardDefaultRes{
			Status:  false,
			Message: "failed to add card in db" + err.Error(),
		})
	}
	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.SetCardDefaultRes{
		Status:  true,
		Message: "Card successfully set as default",
	})
}

func UpdateCustomerSetDefaultCard(customerID, defaultPaymentMethodID string) error {

	setStripeSecretKey := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return errors.New(setStripeSecretKey)
	}
	stripe.Key = secretKey

	params := &stripe.CustomerParams{
		// DefaultSource: stripe.String(defaultPaymentMethodID),
		InvoiceSettings: &stripe.CustomerInvoiceSettingsParams{
			DefaultPaymentMethod: stripe.String(defaultPaymentMethodID),
		},
	}

	_, err := customer.Update(customerID, params)
	if err != nil {
		return errors.New("error while setting card as default ")
	}

	return nil
}

// ======================================================
func ListUserCards(c *fiber.Ctx) error {
	var (
		request   stripeDetailsDto.CardDetailsReq
		cardslist []stripeDetailsDto.PaymentMethodStruct
		// response   stripeDetailsDto. []PaymentMethodStruct
	)

	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "Parsing error: " + err.Error(),
		})
	}

	paymentmethodlist, methodId, err := ListPaymentMethods(request.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "failed to get customer data" + err.Error(),
		})
	}
	userDetails, err := GetUserDetailsByID(request.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "failed to get user data" + err.Error(),
		})
	}
	for i, ele := range paymentmethodlist {
		cardDetail := stripeDetailsDto.PaymentMethodStruct{
			PaymentMethodId:   methodId[i],
			PaymentMethodCard: *ele,
		}

		if userDetails.DefaultCard != nil && userDetails.DefaultCard.Id == methodId[i] {
			cardDetail.IsDefault = true
		} else {
			cardDetail.IsDefault = false
		}

		cardslist = append(cardslist, cardDetail)
	}

	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardListRes{
		Status:   true,
		Message:  "Card details view successfully",
		Response: &cardslist,
	})
}

func ListPaymentMethods(customerID string) ([]*stripe.PaymentMethodCard, []string, error) {
	// var paymentMethodID []string
	var method []string
	setStripeSecretKey := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, nil, fmt.Errorf(setStripeSecretKey)
	}

	stripe.Key = secretKey

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(customerID),
		Type:     stripe.String("card"),
	}

	iter := paymentmethod.List(params)
	var paymentMethods []*stripe.PaymentMethodCard

	for iter.Next() {
		method = append(method, iter.PaymentMethod().ID)
		// paymentMethodID = iter.PaymentMethod().ID

		paymentMethods = append(paymentMethods, iter.PaymentMethod().Card)

	}

	if err := iter.Err(); err != nil {
		return nil, nil, err
	}

	return paymentMethods, method, nil
}

// =============================================================
func DeleteCustomerCard(c *fiber.Ctx) error {
	var request stripeDetailsDto.DeleteCardReq
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.DeleteCard{
			Status:  false,
			Message: "Parsing error,: " + err.Error(),
		})
	}
	err = DeleteCard(request.CardID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.DeleteCard{
			Status:  false,
			Message: "failed to delete card" + err.Error(),
		})
	}
	err = RemoveDefaultCardFromDB(request.UserID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.DeleteCard{
			Status:  false,
			Message: "failed to  delete card" + err.Error(),
		})
	}
	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.DeleteCard{
		Status:  true,
		Message: "Card successfully removed",
	})
}

func DeleteCard(cardId string) error {
	SET_STRIPE_SECRET_KEY := "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return errors.New(SET_STRIPE_SECRET_KEY)
	}
	stripe.Key = secretKey
	params := &stripe.PaymentMethodDetachParams{}
	_, err := paymentmethod.Detach(cardId, params)
	if err != nil {
		return errors.New(" cannot detach payment method")
	}

	return nil
}

func AddDefaultCardIndb(userId primitive.ObjectID, cardId string, cardExpiryMonth int32,
	cardExpiryYear int32) error {
	update := bson.M{
		"$set": bson.M{
			"defaultCard": bson.M{
				"id":          cardId,
				"expiryMonth": cardExpiryMonth,
				"expiryYear":  cardExpiryYear,
			},
		},
	}
	filter := bson.M{"_id": userId, "isDeleted": false}
	_, err := database.GetCollection("users").UpdateOne(context.Background(), filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			errors.New("No user found  ")
		}
		errors.New("error updating user :")

	}

	return nil
}

func RemoveDefaultCardFromDB(userId primitive.ObjectID) error {
	update := bson.M{
		"$unset": bson.M{
			"defaultCardId": "", 
		},
	}
	filter := bson.M{"_id": userId, "isDeleted": false}
	result, err := database.GetCollection("users").UpdateOne(context.Background(), filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("No user found")
		}
		return errors.New("error updating user")
	}

	if result.ModifiedCount == 0 {
		return errors.New("no documents were modified")
	}

	return nil
}

func AddCard(c *fiber.Ctx) error {
	var (
		request     stripeDetailsDto.CardDetailsReq
		setupIntent stripeDetailsDto.SetupIntentDetails
	)
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  false,
			Message: "Parsing error,: " + err.Error(),
		})
	}

	clientSecret, ephemeralKey, err := CreateSetupIntent(request.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardDetailsRes{
			Status:  false,
			Message: "failed to create setup intent" + err.Error(),
		})
	}
	setupIntent.Ephemeralkey = ephemeralKey
	setupIntent.ClientSecret = clientSecret

	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
		Status:   true,
		Message:  "Setup intent created successfully",
		Response: setupIntent,
	})
}

func IsCardExpired(expiryMonth int32, expiryYear int32) bool {
	currentTime := time.Now().UTC()
	currentYear := int32(currentTime.Year())
	if expiryYear > currentYear {
		return false
	} else if expiryYear < currentYear {
		return true
	} else {
		currentMonth := int32(currentTime.Month()) + 1
		if expiryMonth > currentMonth {
			return false
		} else {
			return true
		}
	}
}
func GetLatestPaymentMethod(c *fiber.Ctx) error {
	var request stripeDetailsDto.AddLatestCardAsDefaultReq
	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Parsing error: " + err.Error(),
		})
	}

	var setStripeSecretKey = "Set STRIPE_SECRET_KEY environment variable"
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return fmt.Errorf(setStripeSecretKey)
	}

	stripe.Key = secretKey

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(request.CustomerId),
		Type:     stripe.String("card"),
	}

	iter := paymentmethod.List(params)
	var latestPaymentMethod *stripe.PaymentMethod
	var cardDetails *stripe.PaymentMethodCard
	latesPayTime := time.Now().Unix()
	for iter.Next() {
		pm := iter.PaymentMethod()
		if latestPaymentMethod == nil || pm.Created >= latesPayTime {
			latestPaymentMethod = pm
			cardDetails = pm.Card
		}
	}

	if err := iter.Err(); err != nil {
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while listing payment methods: " + err.Error(),
		})
	}

	if latestPaymentMethod == nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "No payment methods found for the customer",
		})
	}

	if err := UpdateCustomerSetDefaultCard(request.CustomerId, latestPaymentMethod.ID); err != nil {
		return c.Status(400).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Error while updating customer: " + err.Error(),
		})
	}

	expMonth := int32(cardDetails.ExpMonth)
	expYear := int32(cardDetails.ExpYear)

	if err := AddDefaultCardIndb(request.UserId, latestPaymentMethod.ID, expMonth, expYear); err != nil {
		return c.Status(500).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
			Status:  false,
			Message: "Failed to add card in db: " + err.Error(),
		})
	}

	return c.Status(200).JSON(stripeDetailsDto.AddLatestCardAsDefaultRes{
		Status:  true,
		Message: "Card added successfully!",
	})
}
