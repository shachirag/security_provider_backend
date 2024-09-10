package getStreamChatHandler

import (
	"os"

	stream "github.com/GetStream/stream-chat-go/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateStreamGroup(bookingId string, userId string, memberId string, channelName string) (*string, error) {
	apiKey := os.Getenv("GET_STREAM_API_KEY")
	apiSecret := os.Getenv("GET_STREAM_API_SECRET")

	client, err := stream.NewClient(apiKey, apiSecret)
	if err != nil {
		return nil, err
	}

	channelId := primitive.NewObjectID().Hex()

	var data = stream.ChannelRequest{
		Members: []string{userId, memberId},
		ExtraData: map[string]interface{}{
			"name":      channelName,
			"bookingId": bookingId,
		},
	}

	channelObj, err := client.CreateChannel(ctx, "messaging", channelId, userId, &data)
	if err != nil {
		return nil, err
	}

	if channelObj != nil {
		channelId = channelObj.Channel.ID
	}
	return &channelId, nil
}
