package commonApis

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/commonApis"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch All dress codes
// @Description Fetch All dress codes
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} commonApis.BusinessesResDto
// @Router /get-businesses [get]
func FetchBusiness(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var businessEntity entity.BusinessesEntity
	businessFilter := bson.M{"_id": "businesses"}

	err := miscColl.FindOne(ctx, businessFilter).Decode(&businessEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.BusinessesResDto{
				Status:  false,
				Message: "No business found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.BusinessesResDto{
			Status:  false,
			Message: "Failed to fetch business data: " + err.Error(),
		})
	}

	var businesses []commonApis.Businesses
	for _, code := range businessEntity.Businesses {
		businesses = append(businesses, commonApis.Businesses{
			Name:          code.Name,
			// Price:         code.Price,
			SecurityLevel: code.SecurityLevel,
		})
	}

	response := commonApis.BusinessesResDto{
		Status:  true,
		Message: "Business fetched successfully",
		Data:    businesses,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
