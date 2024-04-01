package stripedetailsHandler

import (
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

// @Summary AddCard
// @Description AddCard
// @Tags stripe apis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param stripe body stripeDetailsDto.CardDetailsReq true "AddCard"
// @Produce json
// @Success 200 {object} stripeDetailsDto.CardDetailsRes
// @Router /customer/stripe/addCard [post]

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
