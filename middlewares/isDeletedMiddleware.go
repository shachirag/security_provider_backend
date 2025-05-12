package middlewares

import (
	"context"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

func DeleteMiddlewareUserBlockMiddleware(c *fiber.Ctx) error {
	isDeleted, statusCode, err := IsUserDeleted(c)
	if err != nil {
		return c.Status(statusCode).JSON(ResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if isDeleted {
		return c.Status(statusCode).JSON(ResponseDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	return c.Next()
}

func IsUserDeleted(c *fiber.Ctx) (bool, int, error) {
	INVALID_TOKEN := "Invalid value in token, login again"

	token, ok := c.Locals("guard").(*jwt.Token)
	if !ok || token == nil {
		return false, fiber.StatusUnauthorized, fmt.Errorf(INVALID_TOKEN)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, fiber.StatusUnauthorized, fmt.Errorf(INVALID_TOKEN)
	}

	uId, ok := claims["Id"].(string)
	if !ok {
		return false, fiber.StatusUnprocessableEntity, fmt.Errorf(INVALID_TOKEN)
	}

	userId, err := primitive.ObjectIDFromHex(uId)
	if err != nil {
		return false, fiber.StatusUnprocessableEntity, fmt.Errorf(INVALID_TOKEN)
	}

	var guard entity.SecurityGuardEntity
	filter := bson.M{"_id": userId}
	err = database.GetCollection("securityGuard").FindOne(ctx, filter).Decode(&guard)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, fiber.StatusNotFound, fmt.Errorf("no guard found")
		}
		return false, fiber.StatusInternalServerError, fmt.Errorf("error getting guard: %v", err)
	}

	return guard.IsDeleted, fiber.StatusForbidden, nil
}
