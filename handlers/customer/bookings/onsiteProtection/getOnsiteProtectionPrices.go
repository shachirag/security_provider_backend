package onsiteProtection

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch onsite-protection-prices
// @Description Fetch onsite-protection-prices
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} entourage.GetEntourageMiscResDto
// @Router /customer/get-onsite-protection-prices [get]
func FetchOnsiteProtectionPrices(c *fiber.Ctx) error {

	miscColl := database.GetCollection("misc")

	var miscData entity.OnsiteProtectionMiscEntity
	miscFilter := bson.M{"_id": "onsiteProtection"}

	err := miscColl.FindOne(ctx, miscFilter).Decode(&miscData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.GetOnsiteProtectionMiscResDto{
			Status:  false,
			Message: "Failed to fetch misc data: " + err.Error(),
		})
	}

	convertedData := convertToDto(miscData.OnsiteProtection)

	response := onsiteProtection.GetOnsiteProtectionMiscResDto{
		Status:  true,
		Message: "Misc data fetched successfully",
		Data: onsiteProtection.OnsiteProtectionMisRes{
			OnsiteProtection: convertedData,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func convertToDto(data entity.OnsiteProtectionPricesDetails) onsiteProtection.OnsiteProtectionPricesDetails {
	var guards []onsiteProtection.OnsiteProtectionGuard
	for _, guard := range data.Guards {
		var securityLevels []onsiteProtection.SecurityLevels
		for _, level := range guard.SecurityLevels {
			securityLevels = append(securityLevels, onsiteProtection.SecurityLevels{
				Name:       level.Name,
				Price:      level.Price,
				Hourly:     level.Hourly,
				TimeHourly: level.Hourly,
			})
		}
		guards = append(guards, onsiteProtection.OnsiteProtectionGuard{
			Info:           onsiteProtection.Info{Name: guard.Info.Name, Image: guard.Info.Image},
			SecurityLevels: securityLevels,
		})
	}

	var vehicles []onsiteProtection.Vehicles
	for _, vehicle := range data.Vehicles {
		vehicles = append(vehicles, onsiteProtection.Vehicles{
			Name:  vehicle.Name,
			Price: vehicle.Price,
		})
	}

	return onsiteProtection.OnsiteProtectionPricesDetails{
		Info:          onsiteProtection.Info{Name: data.Info.Name, Image: data.Info.Image},
		Guards:        guards,
		PricePerMile:  data.PricePerMile,
		Vehicles:      vehicles,
		PatrolService: data.PatrolService,
	}
}
