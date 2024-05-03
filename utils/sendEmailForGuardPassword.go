package utils

import (
	"context"
	"security_provider_backend/database"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subjectForGuardEmail = aws.String("Login Credentials")
)

func SendEmailToGuardForPassword(email string, name string, password string) (*ses.SendEmailOutput, error) {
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
					Data:    GuardPasswordEmailBodyHtml(email, name, password),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    GuardPasswordEmailBodyText(email),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subjectForGuardEmail,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}
