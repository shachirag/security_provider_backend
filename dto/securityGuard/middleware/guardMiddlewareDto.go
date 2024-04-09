package guardMiddleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GuardMiddlwareDto struct {
	GuardId primitive.ObjectID
	Email   string
	Role    string
}

func SetGuardMiddlewareData(c *fiber.Ctx) (*GuardMiddlwareDto, error) {
	guard := c.Locals("user").(*jwt.Token)
	claims := guard.Claims.(jwt.MapClaims)

	cId := claims["Id"].(string)
	guardId, err := primitive.ObjectIDFromHex(cId)
	if err != nil {
		return nil, err
	}

	role := claims["role"].(string)
	email := claims["email"].(string)

	guardMiddlwareDto := GuardMiddlwareDto{
		GuardId: guardId,
		Email:   email,
		Role:    role,
	}
	c.Locals("GuardMiddlwareDto", guardMiddlwareDto)
	return &guardMiddlwareDto, nil
}

func GetGuardMiddlewareData(c *fiber.Ctx) GuardMiddlwareDto {
	return c.Locals("GuardMiddlwareDto").(GuardMiddlwareDto)
}
