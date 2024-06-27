package getStreamChatHandler

import (
	"os"

	stream "github.com/GetStream/stream-chat-go/v5"
)

func UpdateStreamUserProfile(userID, userName, imageURL string) error {
	apiKey := os.Getenv("GET_STREAM_API_KEY")
	apiSecret := os.Getenv("GET_STREAM_API_SECRET")

	client, err := stream.NewClient(apiKey, apiSecret)
	if err != nil {
		return err
	}

	userData := stream.User{
		ID:    userID,
		Name:  userName,
		Image: imageURL,
	}

	_, err = client.UpsertUser(ctx, &userData)
	return err
}
