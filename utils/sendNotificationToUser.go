package utils

import (
	"context"
	"log"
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

	_, err := database.GetFirebaseMessagingClient().Send(ctx, message)
	if err != nil {
		log.Printf("Error sending notification: %v\n", err)
	}

	err = SaveNotification(userId, title, body, data)
	if err != nil {
		log.Printf("Error saving notification: %v\n", err)
	}
}
