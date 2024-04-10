package guardAuthentication

import (
	"security_provider_backend/database"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	guardMiddleware "security_provider_backend/dto/securityGuard/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch guard By ID
// @Description Fetch guard By ID
// @Tags guard authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} guardAuthorization.GuardResDto
// @Router /guard/profile/get-guard-data [get]
func FetchGuardById(c *fiber.Ctx) error {

	var guard entity.SecurityGuardEntity

	guardData := guardMiddleware.GetGuardMiddlewareData(c)

	guardColl := database.GetCollection("securityGuard")

	err := guardColl.FindOne(ctx, bson.M{"_id": guardData.GuardId}).Decode(&guard)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardAuthorization.GuardResDto{
				Status:  false,
				Message: "guard not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.GuardResDto{
			Status:  false,
			Message: "Failed to fetch guard from MongoDB: " + err.Error(),
		})
	}

	guardRes := guardAuthorization.GetGuardRes{
		Id:        guard.Id,
		FirstName: guard.FirstName,
		LastName:  guard.LastName,
		Email:     guard.Email,
		Image:     guard.Image,
		PhoneNumber: guardAuthorization.PhoneNumber{
			DialCode:    guard.PhoneNumber.DialCode,
			CountryCode: guard.PhoneNumber.CountryCode,
			Number:      guard.PhoneNumber.Number,
		},
		CreatedAt: guard.CreatedAt,
		UpdatedAt: guard.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(guardAuthorization.GuardResDto{
		Status:  true,
		Message: "Security Guard data retrieved successfully",
		Data:    guardRes,
	})
}
