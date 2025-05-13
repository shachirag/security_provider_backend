package middlewares

import (
	"context"
	"errors"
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
			Message: "Your account has been deleted.",
		})
	}

	return c.Next()
}

func IsUserDeleted(c *fiber.Ctx) (bool, int, error) {
	// INVALID_TOKEN := "Your account has been deleted."

	token, ok := c.Locals("user").(*jwt.Token)
	if !ok || token == nil {
		return false, fiber.StatusUnauthorized, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, fiber.StatusUnauthorized, errors.New("failed to get claims")
	}

	uId, ok := claims["Id"].(string)
	if !ok {
		return false, fiber.StatusUnprocessableEntity, errors.New("failed to get id from token")
	}

	userId, err := primitive.ObjectIDFromHex(uId)
	if err != nil {
		return false, fiber.StatusUnprocessableEntity, errors.New("failed to convert objectId")
	}

	var guard entity.SecurityGuardEntity
	filter := bson.M{"_id": userId}
	err = database.GetCollection("securityGuard").FindOne(ctx, filter).Decode(&guard)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, fiber.StatusNotFound, errors.New("no guard found")
		}
		return false, fiber.StatusInternalServerError, fmt.Errorf("error getting guard: %v", err)
	}

	return guard.IsDeleted, fiber.StatusForbidden, nil
}
