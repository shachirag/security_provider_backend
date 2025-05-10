package securityGuardHandler

import (
	"math"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch securityGuard
// @Description Fetch securityGuard
// @Tags admin securityGuard
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "Filter securityGuard"
// @Produce json
// @Success 200 {object} securityGuard.GetSecurityGuardPaginationRes
// @Router /admin/securityGuard/get-security-guards [get]
func FetchSecurityGuardsWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	searchTitle := c.Query("search", "")

	securityGuardColl := database.GetCollection("securityGuard")

	filter := bson.M{"isDeleted": false}

	if searchTitle != "" {
		filter["firstName"] = bson.M{"$regex": searchTitle, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit

	cursor, err := securityGuardColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(limit)))
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(securityGuard.GetSecurityGuardPaginationRes{
				Status:  false,
				Message: "security Guard not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardPaginationRes{
			Status:  false,
			Message: "Failed to fetch securityGuard from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := securityGuard.SecurityGuardPaginationResponse{
		Total:            0,
		PerPage:          limit,
		CurrentPage:      page,
		TotalPages:       0,
		SecurityGuardRes: []securityGuard.SecurityGuardRes{},
	}

	guardIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var securityGuardData entity.SecurityGuardEntity
		err := cursor.Decode(&securityGuardData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardPaginationRes{
				Status:  false,
				Message: "Failed to decode SecurityGuard data: " + err.Error(),
			})
		}

		guardIds = append(guardIds, securityGuardData.Id)

		itemDataRes := securityGuard.SecurityGuardRes{
			Id:        securityGuardData.Id,
			FirstName: securityGuardData.FirstName,
			LastName:  securityGuardData.LastName,
			Image:     securityGuardData.Image,
			Email:     securityGuardData.Email,
			PhoneNumber: securityGuard.PhoneNumber{
				DialCode:    securityGuardData.PhoneNumber.DialCode,
				CountryCode: securityGuardData.PhoneNumber.CountryCode,
				Number:      securityGuardData.PhoneNumber.Number,
			},
		}

		response.SecurityGuardRes = append(response.SecurityGuardRes, itemDataRes)
	}

	completedBookingCount := getCompletedBookingCount(guardIds)

	for i, guardRes := range response.SecurityGuardRes {
		response.SecurityGuardRes[i].BookingsCompleted = int64(completedBookingCount[guardRes.Id])
	}

	totalCount, err := securityGuardColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardPaginationRes{
			Status:  false,
			Message: "Failed to count plots: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := securityGuard.GetSecurityGuardPaginationRes{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func getCompletedBookingCount(guardIds []primitive.ObjectID) map[primitive.ObjectID]int {
	completedBookingCount := make(map[primitive.ObjectID]int)

	bookingFilter := bson.M{
		"status": "completed",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": bson.M{"$in": guardIds},
			},
		},
		"isDeleted": false,
	}
	bookingCursor, err := database.GetCollection("booking").Find(ctx, bookingFilter)
	if err != nil {
		return completedBookingCount
	}
	defer bookingCursor.Close(ctx)

	for bookingCursor.Next(ctx) {
		var bookingData entity.BookingEntity
		err := bookingCursor.Decode(&bookingData)
		if err != nil {
			continue
		}
		for _, guard := range bookingData.GuardVechileInformation.Guards {
			if containsGuardId(guardIds, guard.Id) {
				completedBookingCount[guard.Id]++
			}
		}
	}

	return completedBookingCount
}

func containsGuardId(guardIds []primitive.ObjectID, guardId primitive.ObjectID) bool {
	for _, id := range guardIds {
		if id == guardId {
			return true
		}
	}
	return false
}
