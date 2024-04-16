package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MiddlwareDto struct {
	Id    primitive.ObjectID
	Email string
	Role  string
}

func SetMiddlewareData(c *fiber.Ctx) (*MiddlwareDto, error) {
	customer := c.Locals("user").(*jwt.Token)
	claims := customer.Claims.(jwt.MapClaims)

	cId := claims["Id"].(string)
	id, err := primitive.ObjectIDFromHex(cId)
	if err != nil {
		return nil, err
	}

	role := claims["role"].(string)
	email := claims["email"].(string)

	middlwareDto := MiddlwareDto{
		Id:    id,
		Email: email,
		Role:  role,
	}
	c.Locals("MiddlwareDto", middlwareDto)
	return &middlwareDto, nil
}

func GetMiddlewareData(c *fiber.Ctx) MiddlwareDto {
	return c.Locals("MiddlwareDto").(MiddlwareDto)
}
