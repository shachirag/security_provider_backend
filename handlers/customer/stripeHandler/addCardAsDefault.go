package stripedetailsHandler

import (
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

// @Summary setDefaultCard
// @Description setDefaultCard
// @Tags stripe apis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param stripe body stripeDetailsDto.SetCardDefaultReq true "setDefaultCard"
// @Produce json
// @Success 200 {object} stripeDetailsDto.SetCardDefaultRes
// @Router /customer/stripe/setDefaultCard [post]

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
