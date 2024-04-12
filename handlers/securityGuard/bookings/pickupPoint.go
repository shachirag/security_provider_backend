package guardBookingHandler

import (
	"os"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/apigatewaymanagementapi"
	"github.com/gofiber/fiber/v2"
)

// @Summary PickUp Point
// @Tags guard bookings
// @Description PickUp Point
// @Produce json
// @Success 200 {object} guardBookings.PickupPointResData
// @Router /guard/bookings/pickUp-point [get]
func GetPickUpPoint(c *fiber.Ctx) error {

	return c.Status(fiber.StatusOK).JSON(guardBookings.PickupPointResData{
		Status:  true,
		Message: "Success",
	})
}

func sendConnectionIDToAPIGateway(connectionID string) error {
	awsRegin := os.Getenv("AWS_REGION")
	sess, err := session.NewSession(&aws.Config{

		Region: aws.String(awsRegin),
	})
	if err != nil {
		return err
	}

	svc := apigatewaymanagementapi.New(sess)
	input := &apigatewaymanagementapi.PostToConnectionInput{
		ConnectionId: aws.String(connectionID),
		Data:         []byte("Connection ID received successfully"),
	}

	_, err = svc.PostToConnection(input)
	if err != nil {
		return err
	}

	return nil
}
