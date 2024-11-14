package securityRideHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch security ride share prices
// @Description Fetch security ride share prices
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} customerAuth.GetMiscResDto
// @Router /customer/get-misc-data [get]
func FetchAllMiscData(c *fiber.Ctx) error {

	miscColl := database.GetCollection("misc")

	var miscData entity.MiscEntity
	miscFilter := bson.M{"_id": "guardInCustomer"}
	err := miscColl.FindOne(ctx, miscFilter).Decode(&miscData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.GetMiscResDto{
			Status:  false,
			Message: "Failed to fetch misc data: " + err.Error(),
		})
	}

	var onsiteSiteGuards []customerAuth.GuardInfo
	for _, guard := range miscData.GuardInCustomer.OnsiteProtection.Guards {
		onsiteSiteGuards = append(onsiteSiteGuards, customerAuth.GuardInfo{
			Info: customerAuth.Info{
				Name:  guard.Info.Name,
				Image: guard.Info.Image,
			},
			PricePerKm: guard.PricePerKm,
			Fees:       ConvertToCustomerAuthFee(guard.Fees),
		})
	}

	var securityRideShareGuards []customerAuth.GuardInfo
	for _, guard := range miscData.GuardInCustomer.SecurityRideShare.Guards {
		securityRideShareGuards = append(securityRideShareGuards, customerAuth.GuardInfo{
			Info: customerAuth.Info{
				Name:  guard.Info.Name,
				Image: guard.Info.Image,
			},
			PricePerKm: guard.PricePerKm,
			Fees:       ConvertToCustomerAuthFee(guard.Fees),
		})
	}

	response := customerAuth.GetMiscResDto{
		Status:  true,
		Message: "Misc data fetched successfully",
		Data: customerAuth.MiscRes{
			GuardsInCustomer: customerAuth.GuardsInCustomer{
				OnsiteProtection: customerAuth.OnsiteProtection{
					GuardInfo: customerAuth.Info{
						Name:  miscData.GuardInCustomer.OnsiteProtection.GuardInfo.Name,
						Image: miscData.GuardInCustomer.OnsiteProtection.GuardInfo.Image,
					},
					Guards: onsiteSiteGuards,
				},
				SecurityRideShare: customerAuth.SecurityRideShare{
					Info: customerAuth.Info{
						Name:  miscData.GuardInCustomer.SecurityRideShare.Info.Name,
						Image: miscData.GuardInCustomer.SecurityRideShare.Info.Image,
					},
					Guards: securityRideShareGuards,
				},
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func ConvertToCustomerAuthFee(entityFees []entity.Fee) []customerAuth.Fee {
	customerAuthFees := make([]customerAuth.Fee, len(entityFees))
	for i, fee := range entityFees {
		customerAuthFees[i] = customerAuth.Fee{
			Hour:  fee.Hour,
			Price: fee.Price,
		}
	}
	return customerAuthFees
}
