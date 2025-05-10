package vechileHandler

import (
	"math"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/vehicle"
	"security_provider_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch vehicle
// @Description Fetch vehicle
// @Tags admin vehicle
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "Filter vehicle"
// @Produce json
// @Success 200 {object} vehicle.GetVehcilePaginationRes
// @Router /admin/vehicle/get-vehicles [get]
func FetchVehicleWithPagination(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))

	searchTitle := c.Query("search", "")

	vehicleColl := database.GetCollection("vehicle")

	filter := bson.M{"isDeleted": false}

	if searchTitle != "" {
		filter["car.assetNumber"] = bson.M{"$regex": searchTitle, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * limit

	cursor, err := vehicleColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(limit)))
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(vehicle.GetVehcilePaginationRes{
				Status:  false,
				Message: "vehicle not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.GetVehcilePaginationRes{
			Status:  false,
			Message: "Failed to fetch vehicle from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := vehicle.VehcilePaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		VehcileRes:  []vehicle.VehcileRes{},
	}

	vehicleIds := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var vehicleData entity.VehicleEntity
		err := cursor.Decode(&vehicleData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(vehicle.GetVehcilePaginationRes{
				Status:  false,
				Message: "Failed to decode vehicle data: " + err.Error(),
			})
		}
		vehicleIds = append(vehicleIds, vehicleData.Id)
		itemDataRes := vehicle.VehcileRes{
			Id:           vehicleData.Id,
			CarNumber:    vehicleData.Car.AssetNumber,
			Image:        vehicleData.Car.Image,
			PolicyNumber: vehicleData.Insurance.PolicyNumber,
		}

		response.VehcileRes = append(response.VehcileRes, itemDataRes)
	}

	completedBookingCount := getVehicleCompletedBookingCount(vehicleIds)

	for i, vehilcleRes := range response.VehcileRes {
		response.VehcileRes[i].BookingsCompleted = int64(completedBookingCount[vehilcleRes.Id])
	}

	totalCount, err := vehicleColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(vehicle.GetVehcilePaginationRes{
			Status:  false,
			Message: "Failed to count Vehciles: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := vehicle.GetVehcilePaginationRes{
		Status:  true,
		Message: "Sucessfully fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func getVehicleCompletedBookingCount(vehicleIds []primitive.ObjectID) map[primitive.ObjectID]int {
	completedBookingCount := make(map[primitive.ObjectID]int)

	bookingFilter := bson.M{
		"guardVechileInformation.vehicles": bson.M{
			"$elemMatch": bson.M{
				"id": bson.M{"$in": vehicleIds},
			},
		},
		"status":    "completed",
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
		for _, vehicle := range bookingData.GuardVechileInformation.Vehicles {
			if containsVehicleId(vehicleIds, vehicle.Id) {
				completedBookingCount[vehicle.Id]++
			}
		}
	}

	return completedBookingCount
}

func containsVehicleId(vehicleIds []primitive.ObjectID, vehicleId primitive.ObjectID) bool {
	for _, id := range vehicleIds {
		if id == vehicleId {
			return true
		}
	}
	return false
}
