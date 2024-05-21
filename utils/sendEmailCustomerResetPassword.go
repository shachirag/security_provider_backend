package utils

import (
	"context"
	"security_provider_backend/database"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	customerResetPasswordSubject = aws.String("otp for reset your password")
)

func SendEmailCustomerResetPassword(to string, name string, otp string) (*ses.SendEmailOutput, error) {
	sesClient := database.GetSesClient()

	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				"securityProvider@yopmail.com",
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    CustomerResetPasswordEmailBodyHtml(name, otp),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    CustomerResetPasswordEmailBodyText(otp),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    customerResetPasswordSubject,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}
