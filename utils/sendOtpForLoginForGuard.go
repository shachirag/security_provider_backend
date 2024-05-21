package utils

import (
	"context"
	"security_provider_backend/database"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var guardLoginSubject = aws.String("OTP to for Login")

func SendEmailForGuardLogin(to string, name string, otp string) (*ses.SendEmailOutput, error) {
	sesClient := database.GetSesClient()

	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				senderEmail,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    GuardLoginOtpEmailBodyHtml(name, otp),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    GuardLoginOtpEmailBodyText(otp),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    guardLoginSubject,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}
