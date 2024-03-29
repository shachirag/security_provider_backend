package stripedetailsHandler

import (
	"context"
	"errors"
	"os"
	"security_provider_backend/database"
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go"
	"github.com/stripe/stripe-go/paymentmethod"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary DeleteCustomerCard
// @Description DeleteCustomerCard
// @Tags stripe apis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param stripe body stripeDetailsDto.DeleteCardReq true "DeleteCustomerCard"
// @Produce json
// @Success 200 {object} stripeDetailsDto.DeleteCard
// @Router /customer/stripe/deleteCard [post]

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

func RemoveDefaultCardFromDB(userId primitive.ObjectID) error {
	update := bson.M{
		"$unset": bson.M{
			"defaultCardId": "",
		},
	}
	filter := bson.M{"_id": userId, "isDeleted": false}
	result, err := database.GetCollection("customer").UpdateOne(context.Background(), filter, update)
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
