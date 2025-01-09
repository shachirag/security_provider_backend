package entourage

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/entourage"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch entouragePackage prices
// @Description Fetch sentouragePackage prices
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} entourage.GetEntourageMiscResDto
// @Router /customer/get-entourage-prices [get]
func FetchEntouragePrices(c *fiber.Ctx) error {

	miscColl := database.GetCollection("misc")

	var miscData entity.EntourageMiscEntity
	miscFilter := bson.M{"_id": "entouragePackage"}

	err := miscColl.FindOne(ctx, miscFilter).Decode(&miscData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(entourage.GetEntourageMiscResDto{
			Status:  false,
			Message: "Failed to fetch misc data: " + err.Error(),
		})
	}

	convertedData := convertToDto(miscData.EntouragePricesDetails)

	response := entourage.GetEntourageMiscResDto{
		Status:  true,
		Message: "Misc data fetched successfully",
		Data: entourage.EntourageMisRes{
			EntouragePricesDetails: convertedData,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func convertToDto(data entity.EntouragePricesDetails) entourage.EntouragePricesDetails {
	var guards []entourage.EntourageGuard
	for _, guard := range data.Guards {
		var securityLevels []entourage.SecurityLevels
		for _, level := range guard.SecurityLevels {
			securityLevels = append(securityLevels, entourage.SecurityLevels{
				Name:       level.Name,
				Price:      level.Price,
				Hourly:     level.Hourly,
				TimeHourly: level.Hourly,
			})
		}
		guards = append(guards, entourage.EntourageGuard{
			Info:           entourage.Info{Name: guard.Info.Name, Image: guard.Info.Image},
			SecurityLevels: securityLevels,
		})
	}

	var vehicles []entourage.Vehicles
	for _, vehicle := range data.Vehicles {
		vehicles = append(vehicles, entourage.Vehicles{
			Name:  vehicle.Name,
			Price: vehicle.Price,
		})
	}

	return entourage.EntouragePricesDetails{
		Info:          entourage.Info{Name: data.Info.Name, Image: data.Info.Image},
		Guards:        guards,
		PricePerMile:  data.PricePerMile,
		Vehicles:      vehicles,
		PatrolService: data.PatrolService,
	}
}
