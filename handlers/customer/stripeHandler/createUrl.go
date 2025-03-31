package stripedetailsHandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"security_provider_backend/database"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/account"
	"github.com/stripe/stripe-go/v76/accountlink"
	"github.com/stripe/stripe-go/v76/bankaccount"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateUrl(connectedAccountId string) (*string, error) {
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, errors.New("set STRIPE_SECRET_KEY environment variable")
	}

	liveurl := os.Getenv("LIVE_URL")
	refreshUrl := liveurl + "/guard/reauth"

	stripe.Key = secretKey
	params := &stripe.AccountLinkParams{
		CollectionOptions: &stripe.AccountLinkCollectionOptionsParams{
			Fields:             stripe.String("eventually_due"),
			FutureRequirements: stripe.String("include"),
		},
		Account:    stripe.String(connectedAccountId),
		Type:       stripe.String("account_onboarding"),
		RefreshURL: stripe.String(refreshUrl),
		ReturnURL:  stripe.String(liveurl + "/guard/return"),
	}
	result, err := accountlink.New(params)
	if err != nil {
		return nil, err
	}
	return &result.URL, nil
}

func generateUrl(accId string) (*string, error) {
	url, err := CreateUrl(accId)
	if err != nil {
		return nil, err
	}
	var sendUrl string
	if url != nil {
		sendUrl = *url
	}

	return &sendUrl, nil
}

func contains(s string, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}

func AccountState(acc *stripe.Account) string {
	reqs := acc.Requirements

	// Check if the account has been rejected
	if reqs.DisabledReason != "" && contains(string(reqs.DisabledReason), "rejected") {
		return "rejected"
	}
	// If both payouts and charges are enabled
	if acc.PayoutsEnabled && acc.ChargesEnabled {
		// If there are pending verifications
		if len(reqs.PendingVerification) > 0 {
			return "verification pending"
		}
		// If there are no issues with the account
		if reqs.DisabledReason == "" && len(reqs.CurrentlyDue) == 0 {
			if len(reqs.EventuallyDue) == 0 {
				return "payout enabled"
			}
			return "enabled (future requirement)"
		}
		return "restricted"
	}

	// If charges are enabled but payouts are not
	if !acc.PayoutsEnabled && acc.ChargesEnabled {
		return "payout disabled"
	}

	// If payouts are enabled but charges are not
	if !acc.ChargesEnabled && acc.PayoutsEnabled {
		return "payout disabled"
	}

	// If there are past due requirements
	if len(reqs.PastDue) > 0 {
		return "restricted (past due)"
	}

	// If there are pending verification items but the account is disabled
	if len(reqs.PendingVerification) > 0 {
		return "verification pending"
	}

	// Default to restricted for any other cases
	return "restricted"
}

func ConnectedAccountsListById(userId primitive.ObjectID, accountId string) (*stripe.Account, error) {
	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, errors.New("set STRIPE_SECRET_KEY environment variable")
	}
	stripe.Key = secretKey

	params := &stripe.AccountParams{}
	result, err := account.GetByID(accountId, params)
	if err != nil {
		return nil, err
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}

	var acc stripe.Account
	err = json.Unmarshal(jsonData, &acc)
	if err != nil {
		return nil, err
	}

	return &acc, nil
}

func GetExternalBankAccount(bankAccountID, accID string) (*string, error) {

	secretKey, hasSecretKey := os.LookupEnv("STRIPE_SECRET_KEY")
	if !hasSecretKey {
		return nil, errors.New("set STRIPE_SECRET_KEY environment variable")
	}
	stripe.Key = secretKey

	params := &stripe.BankAccountParams{
		Account: &accID,
	}

	bankAccount, err := bankaccount.Get(bankAccountID, params)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve bank account: %v", err)
	}

	return &bankAccount.Last4, nil
}

func UpdateSecurityGuardAccountId(id primitive.ObjectID, accountId string) error {
	filter := bson.M{"_id": id}

	update := bson.M{"$set": bson.M{
		"stripeDetails.connectedAccount": bson.M{
			"defaultConnectedAccount":     accountId,
			"isOnboard":                   false,
			"externalAccountStatus":       false,
			"externalAccountChangeReason": "",
			"mccNum":                      "",
		},
	}}

	_, err := database.GetCollection("securityGuard").UpdateOne(context.Background(), filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("no guard found")
		}
		return errors.New("error updating user: " + err.Error())
	}

	return nil
}

func UpdateSecurityGuardConnectedAccStatus(guardId primitive.ObjectID, detailsSubmitted bool, externalAccStatus bool, reason, mccNum string) error {
	filter := bson.M{
		"_id": guardId,
	}
	update := bson.M{
		"$set": bson.M{
			"stripeDetails.connectedAccount.isOnboard":                   detailsSubmitted,
			"stripeDetails.connectedAccount.externalAccountStatus":       externalAccStatus,
			"stripeDetails.connectedAccount.externalAccountChangeReason": reason,
			"stripeDetails.connectedAccount.mccNum":                      mccNum,
		},
	}

	_, err := database.GetCollection("securityGuard").UpdateOne(context.Background(), filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("no guard found")
		}
		return errors.New("error updating user: " + err.Error())
	}
	return nil
}
