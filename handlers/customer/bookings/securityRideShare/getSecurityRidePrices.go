package securityRideHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/securityRideShare"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch security ride share prices
// @Description Fetch security ride share prices
// @Tags customer booking
// @Accept application/json
// @Produce json
// @Success 200 {object} securityRideShare.GetSecurityRideShareMiscResDto
// @Router /customer/get-security-ride-share-prices [get]
func FetchSecurityRideSharePrices(c *fiber.Ctx) error {

	miscColl := database.GetCollection("misc")

	var miscData entity.SecurityRideShareMiscEntity
	miscFilter := bson.M{"_id": "securityRideShare"}
	err := miscColl.FindOne(ctx, miscFilter).Decode(&miscData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.GetSecurityRideShareMiscResDto{
			Status:  false,
			Message: "Failed to fetch misc data: " + err.Error(),
		})
	}

	var vehicles []securityRideShare.Vehicles
	for _, vehicle := range miscData.SecurityRideShareMisEntity.Vehicles {
		vehicles = append(vehicles, securityRideShare.Vehicles{
			Name:  vehicle.Name,
			Price: vehicle.Price,
		})
	}

	response := securityRideShare.GetSecurityRideShareMiscResDto{
		Status:  true,
		Message: "Misc data fetched successfully",
		Data: securityRideShare.SecurityRideShareMisRes{
			SecurityRideShareMisEntity: securityRideShare.SecurityRideSharePricesDetails{
				Info:           securityRideShare.Info{Name: miscData.SecurityRideShareMisEntity.Info.Name, Image: miscData.SecurityRideShareMisEntity.Info.Image},
				Guards:         mapGuards(miscData.SecurityRideShareMisEntity.Guards),
				PricePerMile:   miscData.SecurityRideShareMisEntity.PricePerMile,
				PricePerMinute: miscData.SecurityRideShareMisEntity.PricePerMinute,
				PatrolService:  miscData.SecurityRideShareMisEntity.PatrolService,
				Vehicles:       vehicles,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func mapGuards(guards []entity.SecurityRideShareGuard) []securityRideShare.SecurityRideShareGuard {
	var mappedGuards []securityRideShare.SecurityRideShareGuard
	for _, guard := range guards {
		mappedGuard := securityRideShare.SecurityRideShareGuard{
			Info: securityRideShare.GuardInfoMisc{
				Name:  guard.Info.Name,
				Image: guard.Info.Image,
			},
			Fees:             mapFees(guard.Fees),
			HowMuchTimePrice: mapHowMuchTimePrice(guard.HowMuchTimePrice),
		}
		mappedGuards = append(mappedGuards, mappedGuard)
	}
	return mappedGuards
}

func mapFees(fees []entity.SecurityRideShareFee) []securityRideShare.SecurityRideShareFee {
	var mappedFees []securityRideShare.SecurityRideShareFee
	for _, fee := range fees {
		mappedFees = append(mappedFees, securityRideShare.SecurityRideShareFee{Price: fee.Price})
	}
	return mappedFees
}

func mapHowMuchTimePrice(howMuchTimePrice []entity.HowMuchTimePrice) []securityRideShare.HowMuchTimePrice {
	var mappedTimePrice []securityRideShare.HowMuchTimePrice
	for _, price := range howMuchTimePrice {
		mappedTimePrice = append(mappedTimePrice, securityRideShare.HowMuchTimePrice{Hour: price.Hour, Price: price.Price})
	}
	return mappedTimePrice
}
