package packageHandlers

import (
	"math"
	"security_provider_backend/database"
	packageDto "security_provider_backend/dto/admin/package"
	"security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch package
// @Description Fetch package
// @Tags admin package
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "Filter package name"
// @Produce json
// @Success 200 {object} packageDto.GetPackagePaginationRes
// @Router /admin/packages/get-packages [get]
func FetchPackagePagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	searchTitle := c.Query("search", "")

	packageColl := database.GetCollection("package")

	filter := bson.M{"isDeleted": false}

	if searchTitle != "" {
		filter["name"] = bson.M{"$regex": searchTitle, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit

	cursor, err := packageColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(limit)))
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(packageDto.GetPackagePaginationRes{
				Status:  false,
				Message: "package not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.GetPackagePaginationRes{
			Status:  false,
			Message: "Failed to fetch package from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := packageDto.PackagePaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		PackageRes:  []packageDto.PackageRes{},
	}

	for cursor.Next(ctx) {
		var packageData entity.PackageEntity
		err := cursor.Decode(&packageData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.GetSecurityGuardPaginationRes{
				Status:  false,
				Message: "Failed to decode package data: " + err.Error(),
			})
		}

		itemDataRes := packageDto.PackageRes{
			Id:             packageData.Id,
			Name:           packageData.Name,
			TimeAllotted:   packageData.TimeAllotted,
			GuardsAllotted: packageData.GuardsAllotted,
			ArmedType: packageDto.ArmedType{
				SubType:  packageData.ArmedType.SubType,
				Price:    packageData.ArmedType.Price,
				OverTime: packageData.ArmedType.OverTime,
			},
			UnarmedType: packageDto.UnarmedType{
				SubType:  packageData.UnarmedType.SubType,
				Price:    packageData.UnarmedType.Price,
				OverTime: packageData.UnarmedType.OverTime,
			},
		}

		response.PackageRes = append(response.PackageRes, itemDataRes)
	}

	totalCount, err := packageColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(packageDto.GetPackagePaginationRes{
			Status:  false,
			Message: "Failed to count packages: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := packageDto.GetPackagePaginationRes{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
