package stripedetailsHandler

import (
	"fmt"
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

func AddCard(c *fiber.Ctx) error {
	var (
		request     stripeDetailsDto.AddCardDetailsReq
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
	fmt.Println("ephemeralKey", ephemeralKey)
	fmt.Println("clientSecret", clientSecret)
	fmt.Println("userDetails.CustomerId", userDetails.CustomerId)
	fmt.Println("Setup intent created successfully")

	return c.Status(fiber.StatusAccepted).JSON(stripeDetailsDto.CardDetailsRes{
		Status:   true,
		Message:  "Setup intent created successfully",
		Response: setupIntent,
	})
}
