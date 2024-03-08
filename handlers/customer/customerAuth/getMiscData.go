package customerAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch All Misc data
// @Description Fetch All Misc data
// @Tags customer authorization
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

	var OnsiteArmedfees []customerAuth.Fee
	for _, fee := range miscData.GuardInCustomer.OnsiteProtection.Guards.ArmedGuards.Fees {
		OnsiteArmedfees = append(OnsiteArmedfees, customerAuth.Fee{
			Hour:  fee.Hour,
			Price: fee.Price,
		})
	}

	var OnsiteUnArmedfees []customerAuth.Fee
	for _, fee := range miscData.GuardInCustomer.OnsiteProtection.Guards.UnArmedGuards.Fees {
		OnsiteUnArmedfees = append(OnsiteUnArmedfees, customerAuth.Fee{
			Hour:  fee.Hour,
			Price: fee.Price,
		})
	}

	var rideShareArmedfees []customerAuth.Fee
	for _, fee := range miscData.GuardInCustomer.SecurityRideShare.Guards.ArmedGuards.Fees {
		rideShareArmedfees = append(rideShareArmedfees, customerAuth.Fee{
			Hour:  fee.Hour,
			Price: fee.Price,
		})
	}

	var rideShareUnArmedfees []customerAuth.Fee
	for _, fee := range miscData.GuardInCustomer.SecurityRideShare.Guards.UnArmedGuards.Fees {
		rideShareUnArmedfees = append(rideShareUnArmedfees, customerAuth.Fee{
			Hour:  fee.Hour,
			Price: fee.Price,
		})
	}

	response := customerAuth.GetMiscResDto{
		Status:  true,
		Message: "Misc data fetched successfully",
		Data: customerAuth.MiscRes{
			GuardsInCustomer: customerAuth.GuardsInCustomer{
				OnsiteProtection: customerAuth.OnsiteProtection{
					GuardInfo: customerAuth.Info{
						Name:  miscData.GuardInCustomer.OnsiteProtection.GuardInfo.Info.Name,
						Image: miscData.GuardInCustomer.OnsiteProtection.GuardInfo.Info.Image,
					},
					Guards: customerAuth.Guards{
						ArmedGuards: customerAuth.GuardInfo{
							Info: customerAuth.Info{
								Name:  miscData.GuardInCustomer.OnsiteProtection.Guards.ArmedGuards.Info.Name,
								Image: miscData.GuardInCustomer.OnsiteProtection.Guards.ArmedGuards.Info.Image,
							},
							Fees: OnsiteArmedfees,
						},
						UnArmedGuards: customerAuth.GuardInfo{
							Info: customerAuth.Info{
								Name:  miscData.GuardInCustomer.OnsiteProtection.Guards.UnArmedGuards.Info.Name,
								Image: miscData.GuardInCustomer.OnsiteProtection.Guards.UnArmedGuards.Info.Image,
							},
							Fees: OnsiteUnArmedfees,
						},
					},
				},
				SecurityRideShare: customerAuth.SecurityRideShare{
					Info: customerAuth.Info{
						Name:  miscData.GuardInCustomer.SecurityRideShare.Info.Info.Name,
						Image: miscData.GuardInCustomer.SecurityRideShare.Info.Info.Image,
					},
					Guards: customerAuth.Guards{
						ArmedGuards: customerAuth.GuardInfo{
							Info: customerAuth.Info{
								Name:  miscData.GuardInCustomer.SecurityRideShare.Guards.ArmedGuards.Info.Name,
								Image: miscData.GuardInCustomer.SecurityRideShare.Guards.ArmedGuards.Info.Image,
							},
							Fees: rideShareArmedfees,
						},
						UnArmedGuards: customerAuth.GuardInfo{
							Info: customerAuth.Info{
								Name:  miscData.GuardInCustomer.SecurityRideShare.Guards.UnArmedGuards.Info.Name,
								Image: miscData.GuardInCustomer.SecurityRideShare.Guards.UnArmedGuards.Info.Image,
							},
							Fees: rideShareUnArmedfees,
						},
					},
				},
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
