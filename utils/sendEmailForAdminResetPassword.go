package utils

import (
	"context"
	"security_provider_backend/database"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	forgotPasswordAdminSubject = aws.String("otp for reset your password")
)

func SendEmailForgotPasswordAdmin(to string, name string, otp string) (*ses.SendEmailOutput, error) {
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
					Data:    ForgotPasswordAdminEmailBodyHtml(name, otp),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    ForgotPasswordAdminEmailBodyText(otp),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    forgotPasswordAdminSubject,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}
