package securityGuardHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get Additional Item by ID
// @Tags admin securityGuard
// @Description Get Additional Item by ID
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "securityGuard ID"
// @Produce json
// @Success 200 {object} securityGuard.GetSecurityGuardRes
// @Router /admin/securityGuard/get-security-guard/{id} [get]
func GetSecurityGuardByID(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
	)

	idParam := c.Params("id")
	securityGuardID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.GetSecurityGuardRes{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	filter := bson.M{"_id": securityGuardID}

	var itemData entity.SecurityGuardEntity
	err = securityGuardColl.FindOne(ctx, filter).Decode(&itemData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardRes{
			Status:  false,
			Message: "Failed to fetch securityGuard data: " + err.Error(),
		})
	}

	var qualifications []securityGuard.Qualifications
	for _, qual := range itemData.Qualifications {
		qualifications = append(qualifications, securityGuard.Qualifications{
			Name:     qual.Name,
			Document: qual.Document,
		})
	}

	totalEarnings, err := calculateTotalEarnings(securityGuardID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardRes{
			Status:  false,
			Message: "Failed to calculate total earnings: " + err.Error(),
		})
	}

	itemRes := securityGuard.GetSecurityGuardRes{
		Status:  true,
		Message: "Data fetched successfully",
		Data: securityGuard.SecurityGuardResponse{
			Id:        itemData.Id,
			FirstName: itemData.FirstName,
			LastName:  itemData.LastName,
			Email:     itemData.Email,
			Image:     itemData.Image,
			PhoneNumber: securityGuard.PhoneNumber{
				DialCode:    itemData.PhoneNumber.DialCode,
				CountryCode: itemData.PhoneNumber.CountryCode,
				Number:      itemData.PhoneNumber.Number,
			},
			TotalEarnings: totalEarnings,
			Address:       itemData.Address,
			Reviews: securityGuard.Reviews{
				TotalReviews: itemData.Reviews.TotalReviews,
				AvgRating:    itemData.Reviews.AvgRating,
			},
			Qualifications: qualifications,
			IdProofs:       itemData.IdProofs,
			IsDeleted:      itemData.IsDeleted,
			CreatedAt:      itemData.CreatedAt,
			UpdatedAt:      itemData.UpdatedAt,
		},
	}

	return c.Status(fiber.StatusOK).JSON(itemRes)
}

func calculateTotalEarnings(securityGuardID primitive.ObjectID) (float64, error) {
	filter := bson.M{
		"status": "completed",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": securityGuardID,
			},
		},
		"isDeleted": false,
	}
	cursor, err := database.GetCollection("booking").Find(ctx, filter)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var totalEarnings float64

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return 0, err
		}
		totalEarnings += booking.Price.TotalAmount
	}

	return totalEarnings, nil
}
