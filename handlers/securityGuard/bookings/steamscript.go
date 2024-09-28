package guardBookingHandler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	stream "github.com/GetStream/stream-chat-go/v5"
	"github.com/gofiber/fiber/v2"
)

func GetUnreadChannels(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "User ID is required",
		})
	}

	client, err := stream.NewClient("3x5rf2a9ftja", "gzdzcybrtrnt4ksqggd3vypn8dhfksamcs97zznweu2r4z3fjb2eaqwv87k5hrqj")
	if err != nil {
		fmt.Println("Error initializing GetStream client:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to initialize GetStream client",
		})
	}

	var unreadChannels []string
	limit := 1000 // Adjust the limit as needed (maximum is usually 100)
	offset := 0   // Starting point for pagination

	for {
		queryOptions := stream.QueryOption{
			Filter: map[string]interface{}{
				"members": map[string]interface{}{
					"$in": []string{userID},
				},
				// "name": "Customer-Guard Channel",
			},

			Limit:  limit,
			Offset: offset,
		}

		channelsResponse, err := client.QueryChannels(context.Background(), &queryOptions)
		if err != nil {
			fmt.Println("Error fetching channels:", err)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to fetch channels: " + err.Error(),
			})
		}

		// Exit if there are no more channels to process
		if len(channelsResponse.Channels) == 0 {
			break
		}

		for _, channel := range channelsResponse.Channels {
			fmt.Printf("Channel ID: %s, Members: %+v\n", channel.ID, channel.Members) // Debugging output

			// Check if the user is a member of the channel
			for _, member := range channel.Members {
				if member.User.ID == userID {
					unreadChannels = append(unreadChannels, channel.ID)
					break
				}
			}
		}

		// Update the offset for the next iteration
		offset += limit
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":          true,
		"unread_channels": unreadChannels,
	})
}

func DeleteChannels(c *fiber.Ctx) error {
	// Replace this with your actual channel IDs to delete
	var channelIDs []string
	if err := c.BodyParser(&channelIDs); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Invalid request body",
		})
	}

	// Prefix each channel ID
	for i := range channelIDs {
		channelIDs[i] = "messaging:" + channelIDs[i]
	}

	client, err := stream.NewClient("3x5rf2a9ftja", "gzdzcybrtrnt4ksqggd3vypn8dhfksamcs97zznweu2r4z3fjb2eaqwv87k5hrqj")
	if err != nil {
		fmt.Println("Error initializing GetStream client:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to initialize GetStream client",
		})
	}

	// Deleting channels
	task, err := client.DeleteChannels(context.Background(), channelIDs, false)
	if err != nil {
		fmt.Println("Error deleting channels:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to delete channels: " + err.Error(),
		})
	}

	// Wait for the task to complete
	for {
		response, err := client.GetTask(context.Background(), task.TaskID)
		if err != nil {
			fmt.Println("Error fetching task status:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to get task status",
			})
		}

		if response.Status == "completed" {
			break
		}

		time.Sleep(5 * time.Second)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Channels deleted successfully",
		"taskID":  task.TaskID,
	})
}
