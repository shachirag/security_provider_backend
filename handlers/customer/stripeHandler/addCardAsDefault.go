package stripedetailsHandler

import (
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

func AddCardAsDefault(c *fiber.Ctx) error {
	var request stripeDetailsDto.SetCardDefaultReq
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.SetCardDefaultRes{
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

	err = UpdateCustomerSetDefaultCard(userDetails.CustomerId, request.CardID)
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
