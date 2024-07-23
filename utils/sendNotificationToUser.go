package utils

import (
	"context"
	"security_provider_backend/database"

	"firebase.google.com/go/messaging"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SendNotificationToUser(
	deviceToken string,
	deviceType string,
	title string,
	body string,
	data map[string]string,
	userId primitive.ObjectID,
) {
	var ctx = context.Background()

	var message *messaging.Message = &messaging.Message{
		Data: data,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Token: deviceToken,
	}

	database.GetFirebaseMessagingClient().Send(ctx, message)

	SaveNotification(userId, title, body, data)
}
