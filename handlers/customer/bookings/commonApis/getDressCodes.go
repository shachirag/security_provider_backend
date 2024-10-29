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
// @Success 200 {object} commonApis.DressCodesResDto
// @Router /get-dress-codes [get]
func FetchDressCodes(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	var dressCodesEntity entity.DressCodesEntity
	dressCodeFilter := bson.M{"_id": "dressCode"}

	err := miscColl.FindOne(ctx, dressCodeFilter).Decode(&dressCodesEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.DressCodesResDto{
				Status:  false,
				Message: "No dress codes found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.DressCodesResDto{
			Status:  false,
			Message: "Failed to fetch dressCode data: " + err.Error(),
		})
	}

	var dressCodes []commonApis.DressCodes
	for _, code := range dressCodesEntity.DressCodes {
		dressCodes = append(dressCodes, commonApis.DressCodes{
			Name:  code.Name,
			Image: code.Image,
		})
	}

	response := commonApis.DressCodesResDto{
		Status:  true,
		Message: "Dress codes fetched successfully",
		Data:    dressCodes,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
