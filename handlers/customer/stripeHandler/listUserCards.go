package stripedetailsHandler

import (
	"fmt" // Import the fmt package for printing
	stripeDetailsDto "security_provider_backend/dto/customer/stripeHandler"

	"github.com/gofiber/fiber/v2"
)

func ListUserCards(c *fiber.Ctx) error {
	var (
		request   stripeDetailsDto.CardDetailsReq
		cardslist []stripeDetailsDto.PaymentMethodStruct
	)

	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(400).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "Parsing error: " + err.Error(),
		})
	}

	userDetails, err := GetUserDetailsByID(request.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "Failed to get user data: " + err.Error(),
		})
	}

	paymentmethodlist, methodId, err := ListPaymentMethods(userDetails.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(stripeDetailsDto.CardListRes{
			Status:  false,
			Message: "Failed to get customer data: " + err.Error(),
		})
	}

	// Print the payment method IDs for debugging
	fmt.Println("Payment Method IDs:")
	for _, id := range methodId {
		fmt.Println(id)
	}

	for i, ele := range paymentmethodlist {
		cardDetail := stripeDetailsDto.PaymentMethodStruct{
			PaymentMethodId:   methodId[i],
			PaymentMethodCard: *ele,
		}

		// Check if the current card is the default card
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
