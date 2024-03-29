package stripedetailsHandler

import (
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

// @Summary ListUserCards
// @Description ListUserCards
// @Tags stripe apis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param stripe body stripeDetailsDto.CardDetailsReq true "ListUserCards"
// @Produce json
// @Success 200 {object} stripeDetailsDto.CardListRes
// @Router /customer/stripe/listCard [post]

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
