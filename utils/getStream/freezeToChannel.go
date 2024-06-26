package getStreamChatHandler

import (
	"os"

	stream "github.com/GetStream/stream-chat-go/v5"
)

func FrozeTheChannel(channelId string) error {
	apiKey := os.Getenv("GET_STREAM_API_KEY")
	apiSecret := os.Getenv("GET_STREAM_API_SECRET")

	client, err := stream.NewClient(apiKey, apiSecret)
	if err != nil {
		return err
	}

	_, err = client.Channel("messaging", channelId).Update(ctx, map[string]interface{}{
		"frozen": true,
	}, nil)
	if err != nil {
		return err
	}

	return nil
}
