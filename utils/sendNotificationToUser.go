package utils

import (
	"fmt"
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
) error {

	var message *messaging.Message = &messaging.Message{
		Data: data,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		// Android: &messaging.AndroidConfig{
		// 	CollapseKey: primitive.NewObjectID().Hex(),
		// },
		// APNS: &messaging.APNSConfig{
		// 	Headers: map[string]string{"apns-collapse-id": primitive.NewObjectID().Hex()},
		// },
		Token: deviceToken,
	}

	_, err := database.GetFirebaseMessagingClient().Send(ctx, message)
	if err != nil {
		fmt.Println("send notification error ", err)
		return fmt.Errorf("Error sending notification: %v\n", err)
	}

	err = SaveNotification(&userId, title, body, data)
	if err != nil {
		fmt.Println("save notification error ", err)
		return fmt.Errorf("Error saving notification: %v\n", err)
	}

	return nil
}
