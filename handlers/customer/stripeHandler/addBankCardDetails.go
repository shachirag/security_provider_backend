package stripedetailsHandler

import (
	"errors"
	"log"
	"os"

	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/account"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Get add bank account
// @Summary add bank account
// @Description Retrieve details of a landlord's connected Stripe account, check onboarding status, and external account status.
// @Tags stripe
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} GetSecurityGuardConnectedAccountRes
// @Failure 400 {object} GetSecurityGuardConnectedAccountRes "Invalid request"
// @Failure 402 {object} GetSecurityGuardConnectedAccountRes "Issue with fetching guard details or Stripe interaction"
// @Failure 500 {object} GetSecurityGuardConnectedAccountRes "Internal server error"
// @Router /guard/profile/get-connected-accounts [get]
func GetGuardConnectedAccountDetails(c *fiber.Ctx) error {
	
	var res string
	sendError := func(status int, devMessage, displayMessage string) error {
		return c.Status(status).JSON(GetSecurityGuardConnectedAccountRes{
			Status:         false,
			DevMessage:     devMessage,
			DisplayMessage: displayMessage,
		})
	}

	guardData := middleware.GetMiddlewareData(c)
	if guardData.Id.String() == "" {
		return sendError(fiber.StatusBadRequest, "Guard ID is missing in the request", "Invalid request!")
	}

	var guardEntity *entity.SecurityGuardEntity
	err := database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardData.Id}).Decode(&guardEntity)
	if err != nil {
		return sendError(fiber.StatusInternalServerError, err.Error(), "failed to get guard details")
	}

	log.Println("50")

	if guardEntity.StripeDetails != nil && guardEntity.StripeDetails.ConnectedAccount == nil {
		log.Println("55")

		accountId, err := CreateExpressAccount(guardEntity)
		if err != nil {
			return sendError(402, err.Error(), "There's an issue while creating landlord account!")
		}
		log.Println("58")

		err = UpdateSecurityGuardAccountId(guardData.Id, *accountId)
		if err != nil {
			log.Println(err)
			return sendError(402, err.Error(), "There's an issue while updating landlord account ID!")
		}

		url, err := generateUrl(*accountId)
		if err != nil {
			return sendError(402, err.Error(), "There's an issue while generating onboarding URL!")
		}
		log.Println("69")

		return c.Status(fiber.StatusOK).JSON(GetSecurityGuardConnectedAccountRes{
			Status:         true,
			DevMessage:     "Onboarding is incomplete. Please complete onboarding first!",
			DisplayMessage: "Onboarding is incomplete. Please complete onboarding first!",
			IsAccountAdded: false,
			IsOnboard:      false,
			PayoutEnabled:  false,
			Url:            url,
		})
	}
	log.Println("80")

	accountDetails, err := ConnectedAccountsListById(
		guardData.Id,
		guardEntity.StripeDetails.ConnectedAccount.DefaultConnectedAccount,
	)
	if err != nil {
		return sendError(402, err.Error(), "There's an issue while fetching landlord account details!")
	}
	externalAccStatus := false
	if len(accountDetails.ExternalAccounts.Data) > 0 {
		if accountDetails.ExternalAccounts.Data[0].BankAccount.Status == "errored" || accountDetails.ExternalAccounts.Data[0].BankAccount.Status == "verification_failed" {
			externalAccStatus = false
		} else {
			externalAccStatus = true
		}
		last4, err := GetExternalBankAccount(accountDetails.ExternalAccounts.Data[0].BankAccount.ID, guardEntity.StripeDetails.ConnectedAccount.DefaultConnectedAccount)
		if err != nil {
			return sendError(402, err.Error(), "There's an issue while fetching landlord account details!")
		}
		res = *last4
	}
	log.Println("104")

	reason := AccountState(accountDetails)

	// Update status if account details are valid
	isOnboard := accountDetails.DetailsSubmitted && accountDetails.Capabilities.Transfers == "active" && externalAccStatus
	err = UpdateSecurityGuardConnectedAccStatus(guardData.Id, accountDetails.DetailsSubmitted, externalAccStatus, reason, res)
	if err != nil {
		return sendError(fiber.StatusInternalServerError, err.Error(), "Failed to update landlord connected account status!")
	}
	log.Println("114")

	if isOnboard && (reason == "payout enabled" || reason == "verification pending") {
		return c.Status(fiber.StatusOK).JSON(GetSecurityGuardConnectedAccountRes{
			Status:         true,
			DevMessage:     "Account details retrieved successfully",
			DisplayMessage: "Account details retrieved successfully",
			Response:       &res,
			IsAccountAdded: true,
			PayoutEnabled:  true,
			IsOnboard:      true,
			AccState:       reason,
		})
	}

	// Handle incomplete onboarding
	url, err := generateUrl(guardEntity.StripeDetails.ConnectedAccount.DefaultConnectedAccount)
	if err != nil {
		return sendError(402, err.Error(), "There's an issue while generating onboarding URL!")
	}
	if !isOnboard && (reason != "payout enabled" || reason != "verification pending") {
		return c.Status(fiber.StatusOK).JSON(GetSecurityGuardConnectedAccountRes{
			Status:         true,
			DevMessage:     "Onboarding is incomplete. Please complete onboarding first!",
			DisplayMessage: "Onboarding is incomplete. Please complete onboarding first!",
			Response:       &res,
			IsAccountAdded: true,
			PayoutEnabled:  true,
			IsOnboard:      true,
			AccState:       reason,
			Url:            url,
		})
	}
	return c.Status(fiber.StatusOK).JSON(GetSecurityGuardConnectedAccountRes{
		Status:         true,
		DevMessage:     "Onboarding is incomplete. Please complete onboarding first!",
		DisplayMessage: "Onboarding is incomplete. Please complete onboarding first!",
		IsAccountAdded: false,
		IsOnboard:      false,
		PayoutEnabled:  false,
		Url:            url,
		AccState:       reason,
	})
}

type GetSecurityGuardConnectedAccountRes struct {
	Status         bool    `json:"status"`
	DevMessage     string  `json:"devMessage"`
	DisplayMessage string  `json:"displayMessage"`
	Response       *string `json:"response"`
	PayoutEnabled  bool    `json:"payoutEnabled"`
	IsOnboard      bool    `json:"isOnboard"`
	IsAccountAdded bool    `json:"isAccountAdded"`
	Url            *string `json:"url"`
	AccState       string  `json:"accState"`
}

type ConnectedAccount struct {
	DefaultConnectedAccount     string  `bson:"defaultConnectedAccount"`
	IsOnboard                   bool    `bson:"isOnboard"`
	ExternalAccountStatus       bool    `bson:"externalAccountStatus"`
	ExternalAccountChangeReason *string `bson:"externalAccountChangeReason,omitempty"`
	MccNum                      string  `bson:"mccNum"`
}

func CreateExpressAccount(guardDetails *entity.SecurityGuardEntity) (*string, error) {
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, errors.New("set STRIPE_SECRET_KEY environment variable")
	}

	stripe.Key = secretKey

	firstName := ""
	lastName := ""
	email := ""
	id := primitive.ObjectID{}
	if guardDetails != nil {
		firstName = guardDetails.FirstName
		lastName = guardDetails.LastName
		email = guardDetails.Email
		id = guardDetails.Id
	}

	log.Println("108")
	fullName := firstName + " " + lastName
	params := &stripe.AccountParams{
		Type:         stripe.String(string(stripe.AccountTypeExpress)),
		BusinessType: stripe.String("individual"),
		Country:      stripe.String("US"),
		Email:        stripe.String(email),

		BusinessProfile: &stripe.AccountBusinessProfileParams{
			Name:               &fullName,
			MCC:                stripe.String("6513"),
			ProductDescription: stripe.String("Ascent above rental services us for landlord"),
		},
		Individual: &stripe.PersonParams{
			Email:     &email,
			FirstName: &firstName,
			LastName:  &lastName,
			// Address: &stripe.AddressParams{
			//  City:       stripe.String(customer.Address.City),
			//  Country:    stripe.String(customer.Address.Country),
			//  Line1:      stripe.String(customer.Address.Line1),
			//  PostalCode: stripe.String(customer.Address.PostalCode),
			//  State:      stripe.String(customer.Address.State),
			// },
			// remove leter
			// Phone: stripe.String("0000000000"),
			// DOB: &stripe.PersonDOBParams{
			//  Day:   stripe.Int64(int64(customer.DateOfBirth.Day())),
			//  Month: stripe.Int64(int64(customer.DateOfBirth.Month())),
			//  Year:  stripe.Int64(int64(customer.DateOfBirth.Year())),
			// },
			// Phone: &customer.Phone.Number,
		},
		Capabilities: &stripe.AccountCapabilitiesParams{
			CardPayments: &stripe.AccountCapabilitiesCardPaymentsParams{
				Requested: stripe.Bool(true),
			},
			Transfers: &stripe.AccountCapabilitiesTransfersParams{Requested: stripe.Bool(true)},
		},
		// TOSAcceptance: &stripe.AccountTOSAcceptanceParams{
		//  Date: stripe.Int64(customer.TosAcceptedTime.Unix()),
		//  IP:   stripe.String(contractorDetails.IP),
		// },

		Metadata: map[string]string{
			"userId":   id.Hex(),
			"userType": "guard",
		},
	}
	log.Println("158")

	result, err := account.New(params)
	if err != nil {
		return nil, err
	}
	log.Println("163")

	return &result.ID, nil
}
