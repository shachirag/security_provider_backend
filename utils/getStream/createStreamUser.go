package getStreamChatHandler

import (
	"context"
	"os"

	"time"

	stream "github.com/GetStream/stream-chat-go/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func CreateGetStreamUser(userId primitive.ObjectID, userName string, getStreamId, getStreamToken string) (*string, *string, error) {

	apiKey := os.Getenv("GET_STREAM_API_KEY")
	apiSecret := os.Getenv("GET_STREAM_API_SECRET")

	client, err := stream.NewClient(apiKey, apiSecret)
	if err != nil {
		return nil, nil, err
	}
	// userDetails, err := marketplaceHandler.GetUserDetailsByID(userId)
	// if err != nil {
	// 	return nil, err
	// }

	userData := stream.User{
		ID:   userId.Hex(),
		Name: userName,
		Role: "user",
	}

	upsertedUser, err := client.UpsertUser(ctx, &userData)
	if err != nil {
		return nil, nil, err
	}
	var token string
	if getStreamId == "" && getStreamToken == "" {
		var expire time.Time
		token, err = client.CreateToken(userId.Hex(), expire)
		if err != nil {
			return nil, nil, err
		}
	}
	var streamUserId string
	if upsertedUser != nil {
		streamUserId = upsertedUser.User.ID
	}
	return &streamUserId, &token, nil
}
